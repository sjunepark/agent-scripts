package sjskills

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"slices"
	"strings"
)

const (
	ProjectStateReasonOverrideUnmanaged ProjectStateReason = "override-unmanaged"
	ProjectStateReasonOverrideLink      ProjectStateReason = "override-extra-symlink"
	// This identifies the link text only. It is never valid installed provenance.
	symlinkHashAlgorithm = "symlink-sha256-v1"
)

// ShadowsGlobal reports whether a project copy would mask a global
// installation in this host. Target exceptions never authorize the other host.
func (d DesiredState) ShadowsGlobal(target Target, name string) bool {
	return d.Scope == ScopeProject && slices.Contains(d.GlobalCopies[name], target) && !contains(d.Preserve, name)
}

func (d DesiredState) permitsReplacement(target Target, name string, override bool) bool {
	if contains(d.Preserve, name) {
		return false
	}
	if override || d.ShadowsGlobal(target, name) {
		return true
	}
	for _, skill := range d.Skills {
		if skill.Name == name && skill.Manager == ManagerSkillsCLI && skill.SourceID != "" && slices.Contains(skill.Targets, target) {
			return d.Scope == ScopeGlobal || strings.HasPrefix(skill.Origin, "profile:")
		}
	}
	return false
}

// ClassifyProjectWithOverride extends central precedence to direct copies
// and unowned extra links for this invocation.
func ClassifyProjectWithOverride(desired DesiredState, expected map[string]TreeHash, inventory ProjectInventory) (ProjectClassification, error) {
	return classifyProject(desired, expected, inventory, true)
}

// ClassifyGlobalWithOverride leaves the global selection and protected paths intact.
func ClassifyGlobalWithOverride(registry Registry, desired DesiredState, expected map[string]TreeHash, inventory GlobalInventory) (GlobalClassification, error) {
	return classifyGlobal(registry, desired, expected, inventory, true)
}

func reconcileUnowned(desired DesiredState, states []ProjectState, roots []ProjectSkillsRootInventory, records []ProvenanceRecord, override bool) {
	links := make(map[string]TreeHash)
	for _, root := range roots {
		if !root.Safe {
			continue
		}
		for _, entry := range root.Entries {
			if entry.Kind == InventoryEntrySymlink && entry.Problem == InventoryProblemSymlinkNotHashed &&
				entry.LinkTarget != "" && isPortableName(entry.Name) {
				links[projectPlacementKey(root.Target, entry.Name)] = symlinkHash(entry.LinkTarget)
			}
		}
	}
	// A record at a link may represent a replaced managed copy or a source
	// conflict. Neither is evidence for an unowned override.
	for _, record := range records {
		delete(links, projectPlacementKey(record.Target, record.Skill))
	}
	for i := range states {
		state := &states[i]
		if state.Skill == "" {
			continue
		}
		allowed := desired.permitsReplacement(state.Target, state.Skill, override)
		linkHash, link := links[projectPlacementKey(state.Target, state.Skill)]
		if desired.Scope == ScopeProject && !desired.ShadowsGlobal(state.Target, state.Skill) &&
			(state.Reason == ProjectStateReasonNotDesired || (link && !allowed && state.Expected == nil)) {
			state.Kind, state.Action, state.Reason = ProjectStateUnmanaged, PlanActionUnchanged, ProjectStateReasonUnmanagedEntryPreserved
			continue
		}
		if !allowed || state.Action != PlanActionBlocked {
			continue
		}
		switch state.Reason {
		case ProjectStateReasonDesiredPathUnmanaged:
			// The ordinary classifier already verified the directory and
			// established the absence of a provenance record.
		case ProjectStateReasonExpectedCopyIsSymlink, ProjectStateReasonCurrentEntryUnverifiable:
			if !link {
				continue
			}
			state.Current = &linkHash
			if state.Expected == nil {
				state.Kind, state.Action = ProjectStateUnmanaged, PlanActionQuarantine
				state.Reason, state.Expected = ProjectStateReasonOverrideLink, cloneTreeHashPointer(&linkHash)
				continue
			}
		default:
			continue
		}
		state.Kind, state.Action = ProjectStateUnmanaged, PlanActionUpdate
		state.Reason = ProjectStateReasonOverrideUnmanaged
	}
}

func symlinkHash(target string) TreeHash {
	sum := sha256.Sum256([]byte(target))
	return TreeHash{Algorithm: symlinkHashAlgorithm, Digest: hex.EncodeToString(sum[:])}
}

func hashPlacementAs(path, algorithm string) (TreeHash, error) {
	if algorithm != symlinkHashAlgorithm {
		return hashSkillTreeAs(path, algorithm)
	}
	target, err := os.Readlink(path)
	if err != nil {
		return TreeHash{}, err
	}
	return symlinkHash(target), nil
}

func placementModeMatches(info os.FileInfo, algorithm string) bool {
	if algorithm == symlinkHashAlgorithm {
		return info.Mode()&os.ModeSymlink != 0
	}
	return info.IsDir() && info.Mode()&os.ModeSymlink == 0
}

// Quarantine records the preimage algorithm. A link can only be replaced
// with a newly materialized v3 directory, never another link.
func replacementHashAlgorithm(old string) string {
	if old == symlinkHashAlgorithm {
		return TreeHashAlgorithmSHA256V3
	}
	return old
}

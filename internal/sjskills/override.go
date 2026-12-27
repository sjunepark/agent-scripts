package sjskills

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
)

const (
	ProjectStateReasonOverrideUnmanaged ProjectStateReason = "override-unmanaged"
	ProjectStateReasonOverrideLink      ProjectStateReason = "override-extra-symlink"
	// This identifies the link text only. It is never valid installed provenance.
	symlinkHashAlgorithm = "symlink-sha256-v1"
)

// ClassifyProjectWithOverride permits recoverable unowned conflicts only for
// this invocation. Ordinary status checks continue to show them as conflicts.
func ClassifyProjectWithOverride(desired DesiredState, expected map[string]TreeHash, inventory ProjectInventory) (ProjectClassification, error) {
	result, err := ClassifyProject(desired, expected, inventory)
	if err == nil && inventory.StateTrusted {
		allowUnownedQuarantine(result.States, inventory.Roots, inventory.State.Records)
	}
	return result, err
}

// ClassifyGlobalWithOverride leaves the fixed baseline and protected paths intact.
func ClassifyGlobalWithOverride(registry Registry, desired DesiredState, expected map[string]TreeHash, inventory GlobalInventory) (GlobalClassification, error) {
	result, err := ClassifyGlobal(registry, desired, expected, inventory)
	if err == nil && inventory.StateTrusted {
		allowUnownedQuarantine(result.Managed.States, inventory.Roots, inventory.State.Records)
	}
	return result, err
}

func allowUnownedQuarantine(states []ProjectState, roots []ProjectSkillsRootInventory, records []ProvenanceRecord) {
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
		if state.Action != PlanActionBlocked {
			continue
		}
		switch state.Reason {
		case ProjectStateReasonDesiredPathUnmanaged:
			// The ordinary classifier already verified the directory and
			// established the absence of a provenance record.
		case ProjectStateReasonExpectedCopyIsSymlink, ProjectStateReasonCurrentEntryUnverifiable:
			hash, ok := links[projectPlacementKey(state.Target, state.Skill)]
			if !ok {
				continue
			}
			state.Current = &hash
			if state.Expected == nil {
				state.Kind, state.Action = ProjectStateUnmanaged, PlanActionQuarantine
				state.Reason, state.Expected = ProjectStateReasonOverrideLink, cloneTreeHashPointer(&hash)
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

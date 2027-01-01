package sjskills

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"time"
)

// AdvisoryFreshness describes upstream evidence, independently of local drift.
type AdvisoryFreshness string

const (
	AdvisoryFresh       AdvisoryFreshness = "fresh"
	AdvisoryStale       AdvisoryFreshness = "stale"
	AdvisoryUnavailable AdvisoryFreshness = "unavailable"
)

type AdvisoryCategory string

const (
	AdvisoryUpdate   AdvisoryCategory = "update"
	AdvisoryMissing  AdvisoryCategory = "missing"
	AdvisoryExtra    AdvisoryCategory = "extra"
	AdvisoryConflict AdvisoryCategory = "conflict"
)

type AdvisoryFinding struct {
	Category AdvisoryCategory `json:"category"`
	Skill    string           `json:"skill"`
	Target   Target           `json:"target"`
	Reason   string           `json:"reason"`
}

// Advisory carries no authority to apply. Findings always describe a new local
// inventory; ObservedAt refers only to the complete expected-content snapshot.
type Advisory struct {
	Scope         Scope             `json:"scope"`
	Freshness     AdvisoryFreshness `json:"freshness"`
	ObservedAt    *time.Time        `json:"observedAt,omitempty"`
	Cached        bool              `json:"cached"`
	Findings      []AdvisoryFinding `json:"findings"`
	Error         string            `json:"error,omitempty"`
	ReviewCommand string            `json:"reviewCommand"`
}

func newAdvisory(scope Scope) Advisory {
	command := "sjskills plan"
	if scope == ScopeGlobal {
		command += " --global"
	}
	return Advisory{Scope: scope, Freshness: AdvisoryUnavailable, Findings: []AdvisoryFinding{}, ReviewCommand: command}
}
func validateAdvisories(values []Advisory) error {
	seen := map[Scope]bool{}
	for _, a := range values {
		if (a.Scope != ScopeGlobal && a.Scope != ScopeProject) || seen[a.Scope] {
			return errors.New("invalid advisory scope")
		}
		seen[a.Scope] = true
		if a.ReviewCommand != newAdvisory(a.Scope).ReviewCommand {
			return errors.New("invalid advisory review command")
		}
		switch a.Freshness {
		case AdvisoryFresh, AdvisoryStale:
			if a.ObservedAt == nil || a.ObservedAt.IsZero() {
				return errors.New("missing advisory observation")
			}
		case AdvisoryUnavailable:
			if a.ObservedAt != nil || len(a.Findings) != 0 || a.Error == "" {
				return errors.New("invalid unavailable advisory")
			}
		default:
			return errors.New("invalid advisory freshness")
		}
		for _, f := range a.Findings {
			if f.Category != AdvisoryUpdate && f.Category != AdvisoryMissing && f.Category != AdvisoryExtra && f.Category != AdvisoryConflict {
				return errors.New("invalid advisory category")
			}
			if f.Target != "" && f.Target != TargetAgents && f.Target != TargetClaude {
				return errors.New("invalid advisory target")
			}
			if f.Reason == "" {
				return errors.New("missing advisory reason")
			}
		}
	}
	return nil
}
func summarizeStatus(plan Plan) []AdvisoryFinding {
	findings := []AdvisoryFinding{}
	for _, op := range plan.Operations {
		var category AdvisoryCategory
		switch op.Action {
		case PlanActionInstall:
			category = AdvisoryMissing
		case PlanActionUpdate:
			category = AdvisoryUpdate
		case PlanActionUnchanged:
			// Exact bytes still await a provenance rewrite on apply.
			if op.Reason != string(ProjectStateReasonFormerSourceIdentity) {
				continue
			}
			category = AdvisoryUpdate
		case PlanActionQuarantine:
			category = AdvisoryExtra
		case PlanActionBlocked:
			category = AdvisoryConflict
		default:
			continue
		}
		findings = append(findings, AdvisoryFinding{category, op.Skill, op.Target, op.Reason})
	}
	sort.Slice(findings, func(i, j int) bool {
		a, b := findings[i], findings[j]
		if a.Category != b.Category {
			return a.Category < b.Category
		}
		if a.Skill != b.Skill {
			return a.Skill < b.Skill
		}
		if a.Target != b.Target {
			return a.Target < b.Target
		}
		return a.Reason < b.Reason
	})
	return findings
}

// StatusScope is resolved afresh before looking up advisory evidence. Its
// identity includes every desired/source/install input and the loaded registry.
type StatusScope struct {
	Root     string
	Registry Registry
	Plan     Plan
}

func ResolveStatusScope(directory string, registry Registry, global bool, globalProfiles ...string) (StatusScope, error) {
	request := ResolveRequest{Registry: registry, Global: global, GlobalProfiles: globalProfiles}
	root := directory
	if !global {
		project, err := DiscoverProjectRoot(directory)
		if err != nil {
			return StatusScope{}, err
		}
		manifest, err := ReadManifest(project.ManifestPath)
		if err != nil {
			return StatusScope{}, err
		}
		request.Manifest = &manifest
		request.ProjectRoot = project.Root
		root = project.Root
	}
	canonical, err := filepath.EvalSymlinks(root)
	if err != nil {
		return StatusScope{}, err
	}
	root, err = filepath.Abs(canonical)
	if err != nil {
		return StatusScope{}, err
	}
	plan, err := BuildPlan(request)
	if err != nil {
		return StatusScope{}, err
	}
	return StatusScope{root, registry, plan}, nil
}

// Matches checks whether command-produced hashes belong to this exact scope.
func (s StatusScope) Matches(other StatusScope) bool { return s.identity() == other.identity() }

func (s StatusScope) identity() string {
	registry := s.Registry
	registry.Profiles = make(map[string]Profile, len(s.Registry.Profiles))
	for name, profile := range s.Registry.Profiles {
		profile.Access = profile.Access.Effective()
		registry.Profiles[name] = profile
	}
	desired := cloneDesiredState(s.Plan.Desired)
	for i := range desired.Skills {
		desired.Skills[i].Access = desired.Skills[i].Access.Effective()
	}
	data, _ := json.Marshal(struct {
		Root      string
		Registry  Registry
		Desired   DesiredState
		CLI, Hash string
		Format    int
	}{s.Root, registry, desired, SkillsCLIVersion, TreeHashAlgorithmSHA256V3, statusCacheVersion})
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
func (s StatusScope) cacheKey() string {
	// Only upstream materialization inputs belong here. Roots, placement targets,
	// profile names, and registry metadata affect local classification, which is
	// always recomputed. Local sources are hashed on every check, never cached.
	// Keep Matches stricter for command-produced snapshots.
	type input struct {
		Name, Source string
		Mode         InstallMode
		FullDepth    bool
		Access       Access
	}
	inputs := make([]input, 0, len(s.Plan.Desired.Skills))
	for _, skill := range s.Plan.Desired.Skills {
		if skill.Manager == ManagerSkillsCLI && skill.LocalPath == "" {
			inputs = append(inputs, input{skill.Name, skill.Source, skill.Mode, skill.FullDepth, skill.Access.Effective()})
		}
	}
	sort.Slice(inputs, func(i, j int) bool { return inputs[i].Name < inputs[j].Name })
	data, _ := json.Marshal(struct {
		Inputs    []input
		CLI, Hash string
		Format    int
	}{inputs, SkillsCLIVersion, TreeHashAlgorithmSHA256V3, statusCacheVersion})
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// InspectStatusPlan reuses the reconciliation inventory, ownership classifier,
// and plan translator. No cached findings or provenance are accepted here.
func InspectStatusPlan(s StatusScope, expected map[string]TreeHash) (Plan, error) {
	if s.Plan.Desired.Scope == ScopeGlobal {
		layout, err := LayoutForGlobal(s.Root)
		if err != nil {
			return Plan{}, err
		}
		inventory, err := InspectGlobal(layout)
		if err != nil {
			return Plan{}, err
		}
		classification, err := ClassifyGlobal(s.Registry, s.Plan.Desired, expected, inventory)
		if err != nil {
			return Plan{}, err
		}
		return TranslateGlobalClassification(s.Plan, classification)
	}
	layout, err := LayoutForProject(s.Root)
	if err != nil {
		return Plan{}, err
	}
	inventory, err := InspectProject(layout)
	if err != nil {
		return Plan{}, err
	}
	classification, err := ClassifyProject(s.Plan.Desired, expected, inventory)
	if err != nil {
		return Plan{}, err
	}
	return TranslateProjectClassification(s.Plan, classification)
}

const StatusRefreshBudget = 30 * time.Second
const statusRefreshInterval = 24 * time.Hour
const statusRetryInterval = 15 * time.Minute

// StatusSnapshot is disposable expected-content evidence, never an apply session.
type StatusSnapshot struct {
	Expected   map[string]TreeHash
	ObservedAt time.Time
}
type StatusRefresh func(context.Context, []DesiredSkill) (StatusSnapshot, error)
type StatusService struct {
	CacheRoot string
	Now       func() time.Time
	Refresh   StatusRefresh
}

func (s StatusService) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}
func RefreshStatusSnapshot(ctx context.Context, skills []DesiredSkill) (StatusSnapshot, error) {
	materialized, err := NewMaterializer(MaterializerConfig{UseCache: true}).Materialize(ctx, skills)
	if err != nil {
		if materialized != nil {
			_ = materialized.Cleanup()
		}
		return StatusSnapshot{}, err
	}
	if materialized == nil {
		return StatusSnapshot{}, errors.New("no snapshot")
	}
	verifyErr := materialized.Verify()
	expected := map[string]TreeHash{}
	if verifyErr == nil {
		for _, snapshot := range materialized.Snapshots() {
			if snapshot == nil {
				verifyErr = errors.New("nil snapshot")
				break
			}
			expected[snapshot.Skill.Name] = snapshot.Hash
		}
	}
	cleanupErr := materialized.Cleanup()
	if verifyErr != nil || cleanupErr != nil {
		return StatusSnapshot{}, errors.New("snapshot verification or cleanup failed")
	}
	return StatusSnapshot{expected, time.Now().UTC()}, nil
}

// statusCachedDesired is the part of a scope whose expected content comes
// from the upstream cache. Local sources change with the working tree, so
// Check hashes them afresh instead.
func statusCachedDesired(desired DesiredState) DesiredState {
	cached := DesiredState{Scope: desired.Scope, Skills: make([]DesiredSkill, 0, len(desired.Skills))}
	for _, skill := range desired.Skills {
		if skill.LocalPath == "" {
			cached.Skills = append(cached.Skills, skill)
		}
	}
	return cached
}

func cachedStatusExpected(cached DesiredState, expected map[string]TreeHash) map[string]TreeHash {
	result := make(map[string]TreeHash, len(cached.Skills))
	for _, skill := range cached.Skills {
		if hash, ok := expected[skill.Name]; ok && skill.Manager == ManagerSkillsCLI {
			result[skill.Name] = hash
		}
	}
	return result
}

// withLocalStatusExpected adds the current tree hash of every local source.
func withLocalStatusExpected(desired DesiredState, cached map[string]TreeHash) (map[string]TreeHash, error) {
	expected := make(map[string]TreeHash, len(desired.Skills))
	for name, hash := range cached {
		expected[name] = hash
	}
	for _, skill := range desired.Skills {
		if skill.Manager != ManagerSkillsCLI || skill.LocalPath == "" {
			continue
		}
		_, hash, err := inspectLocalSkillSource(skill, MaterializerLimits{})
		if err != nil {
			return nil, err
		}
		expected[skill.Name] = hash
	}
	return expected, nil
}

func validStatusExpected(desired DesiredState, expected map[string]TreeHash) bool {
	count := 0
	for _, skill := range desired.Skills {
		if skill.Manager != ManagerSkillsCLI {
			continue
		}
		count++
		h, ok := expected[skill.Name]
		if !ok || h.Algorithm != TreeHashAlgorithmSHA256V3 || !lowercaseDigestPattern.MatchString(h.Digest) {
			return false
		}
	}
	return len(expected) == count
}
func (s StatusService) Check(ctx context.Context, scope StatusScope, reusable *StatusSnapshot) Advisory {
	result := newAdvisory(scope.Plan.Desired.Scope)
	cachedDesired := statusCachedDesired(scope.Plan.Desired)
	now := s.now()
	if !hasSkillsCLIPlacement(cachedDesired) {
		// No upstream content is needed, so the cache and its lock cannot
		// make live local status unavailable.
		return s.inspectStatus(result, scope, map[string]TreeHash{}, now)
	}
	entry, err := s.read(scope)
	if err != nil {
		entry = statusCacheEntry{Version: statusCacheVersion, Identity: scope.cacheKey()}
	}
	result.Cached = true
	if reusable != nil && validStatusExpected(scope.Plan.Desired, reusable.Expected) && !reusable.ObservedAt.IsZero() && !reusable.ObservedAt.After(now) {
		entry = statusCacheEntry{Version: statusCacheVersion, Identity: scope.cacheKey(), Expected: cachedStatusExpected(cachedDesired, reusable.Expected), ObservedAt: reusable.ObservedAt}
		result.Cached = false
		if err := s.publish(scope, entry); err != nil {
			result.Error = "status cache could not be written"
		}
	} else if !entry.fresh(now) && entry.retryDue(now) {
		unlock, lockErr := s.lock(scope)
		if lockErr != nil {
			result.Error = "upstream status could not be refreshed (cache unavailable or another check active)"
		} else {
			// A peer may have completed either a refresh or a failed attempt between
			// our lookup and lock acquisition. Both snapshot and cooldown are reused.
			if latest, readErr := s.read(scope); readErr == nil {
				entry = latest
			}
			now = s.now()
			if !entry.fresh(now) {
				if !entry.retryDue(now) {
					result.Error = "upstream status could not be refreshed; retry cooldown active"
				} else {
					refresh := s.Refresh
					if refresh == nil {
						refresh = RefreshStatusSnapshot
					}
					snapshot, refreshErr := refresh(ctx, cachedDesired.Skills)
					finished := s.now()
					if refreshErr == nil && ctx.Err() == nil && validStatusExpected(cachedDesired, snapshot.Expected) && !snapshot.ObservedAt.IsZero() && !snapshot.ObservedAt.After(finished) {
						entry = statusCacheEntry{Version: statusCacheVersion, Identity: scope.cacheKey(), Expected: snapshot.Expected, ObservedAt: snapshot.ObservedAt}
						result.Cached = false
					} else {
						entry.RetryAt = finished.Add(statusRetryInterval)
						result.Error = "upstream status could not be refreshed"
					}
					if err := s.write(scope, entry); err != nil {
						if result.Error != "" {
							result.Error += "; status cache could not be written"
						} else {
							result.Error = "status cache could not be written"
						}
					}
					s.prune(scope)
				}
			}
			unlock()
		}
	} else if !entry.fresh(now) {
		result.Error = "upstream status could not be refreshed; retry cooldown active"
	}
	if entry.ObservedAt.IsZero() || !validStatusExpected(cachedDesired, entry.Expected) {
		result.Cached = false
		if result.Error == "" {
			result.Error = "upstream status unavailable"
		}
		return result
	}
	result.ObservedAt = &entry.ObservedAt
	result.Freshness = AdvisoryFresh
	if !entry.fresh(s.now()) {
		result.Freshness = AdvisoryStale
		result.Cached = true
	}
	return s.inspectStatus(result, scope, entry.Expected, entry.ObservedAt)
}

// inspectStatus adds live local hashes to cached upstream evidence observed at
// observedAt and classifies the current inventory.
func (s StatusService) inspectStatus(result Advisory, scope StatusScope, cached map[string]TreeHash, observedAt time.Time) Advisory {
	if result.ObservedAt == nil {
		result.ObservedAt = &observedAt
		result.Freshness = AdvisoryFresh
	}
	expected, err := withLocalStatusExpected(scope.Plan.Desired, cached)
	if err != nil {
		result.Freshness = AdvisoryUnavailable
		result.ObservedAt = nil
		result.Error = err.Error()
		return result
	}
	plan, err := InspectStatusPlan(scope, expected)
	if err != nil {
		result.Freshness = AdvisoryUnavailable
		result.ObservedAt = nil
		result.Error = fmt.Sprintf("%s local status could not be inspected", scope.Plan.Desired.Scope)
		return result
	}
	result.Findings = summarizeStatus(plan)
	return result
}

package sjskills

import (
	"fmt"
	"sort"
)

// Resolve dispatches the two pure desired-state scopes behind one stable
// request boundary for later filesystem/process adapters.
func Resolve(request ResolveRequest) (DesiredState, error) {
	if request.Global {
		return ResolveGlobal(request.Registry)
	}
	if request.Manifest == nil {
		return DesiredState{}, &ValidationErrors{Issues: []Issue{{
			Code: IssueEmptySelection, Path: "manifest", Message: "project resolution requires a manifest",
		}}}
	}
	return ResolveProject(request.Registry, *request.Manifest, request.ProjectRoot)
}

// BuildPlan derives stable warnings/evidence without reading files, invoking
// processes, using credentials, or contacting a source.
func BuildPlan(request ResolveRequest) (Plan, error) {
	desired, err := Resolve(request)
	if err != nil {
		return Plan{}, err
	}
	plan := Plan{
		Desired:    desired,
		Operations: []PlanOperation{},
		Warnings:   []Warning{},
		Evidence: []Evidence{
			{Kind: "resolution", Detail: fmt.Sprintf("resolved %d desired skills", len(desired.Skills))},
		},
	}
	if desired.Scope == ScopeProject {
		for _, name := range desired.Preserve {
			plan.Warnings = append(plan.Warnings, Warning{Code: "project-preserved", Message: fmt.Sprintf("leaving %s untouched in both project roots per manifest.preserve", name)})
		}
		for _, direct := range request.Manifest.Direct {
			if contains(desired.Preserve, direct.Name) {
				continue
			}
			origin := ""
			if contains(request.Registry.Global.Baseline, direct.Name) {
				origin = "global baseline"
			} else {
				for _, skill := range desired.Skills {
					if skill.Name == direct.Name && skill.Origin != "direct" {
						origin = skill.Origin
						break
					}
				}
			}
			if origin != "" {
				plan.Warnings = append(plan.Warnings, Warning{Code: "direct-shadowed", Message: fmt.Sprintf("ignoring direct %s selected by %s", direct.Name, origin)})
			}
		}
	}
	for _, skill := range desired.Skills {
		if skill.LocalPath != "" && !isPortableLocalSource(skill.Source) {
			plan.Warnings = append(plan.Warnings, Warning{Code: "machine-specific-source", Message: fmt.Sprintf("%s uses local source %s, which is absolute or outside the project; other checkouts need the same path", skill.Name, skill.Source)})
		}
		switch skill.Manager {
		case ManagerManual:
			plan.Warnings = append(plan.Warnings, Warning{Code: "manual-action", Message: fmt.Sprintf("%s requires its recorded manual provisioning procedure", skill.Name)})
		case ManagerWorkflow:
			plan.Warnings = append(plan.Warnings, Warning{Code: "workflow-action", Message: fmt.Sprintf("%s is provided by workflow %s", skill.Name, skill.Workflow)})
		}
	}
	return plan, nil
}

// ResolveGlobal selects only the fixed baseline. It is intentionally
// independent of project manifests and contains no machine/profile input.
func ResolveGlobal(registry Registry) (DesiredState, error) {
	if err := ValidateRegistry(registry); err != nil {
		return DesiredState{}, err
	}
	state := DesiredState{Scope: ScopeGlobal, Skills: make([]DesiredSkill, 0, len(registry.Global.Baseline))}
	seen := make(map[string]string, len(registry.Global.Baseline))
	for _, name := range registry.Global.Baseline {
		if previous, exists := seen[name]; exists {
			return DesiredState{}, collisionError("global baseline", name, previous)
		}
		seen[name] = "global baseline"
		declaration := declarationByName(registry, name)
		state.Skills = append(state.Skills, resolveCentralSkill(registry, declaration, ScopeGlobal, "global baseline"))
	}
	sortDesiredSkills(state.Skills)
	return state, nil
}

// ResolveProject prefers the baseline and selected profiles over direct
// entries. Validate the entire manifest before skipping shadowed sources.
func ResolveProject(registry Registry, manifest Manifest, projectRoot string) (DesiredState, error) {
	if err := ValidateManifest(registry, manifest); err != nil {
		return DesiredState{}, err
	}
	state := DesiredState{
		Scope: ScopeProject, Skills: []DesiredSkill{},
		Preserve:     copyStrings(manifest.Preserve),
		GlobalCopies: make(map[string][]Target),
	}
	selected := make(map[string]string)
	declarations := make(map[string]SkillDeclaration, len(registry.Skills))
	for _, declaration := range registry.Skills {
		declarations[declaration.Name] = declaration
	}
	for _, name := range registry.Global.Baseline {
		selected[name] = "global baseline"
		if declarations[name].Manager == ManagerSkillsCLI {
			state.GlobalCopies[name] = effectiveTargets(registry, name)
		}
	}
	for _, profileName := range manifest.Profiles {
		for _, name := range registry.Profiles[profileName].Skills {
			origin := "profile:" + profileName
			if previous, exists := selected[name]; exists {
				return DesiredState{}, collisionError(origin, name, previous)
			}
			selected[name] = origin
			if contains(manifest.Preserve, name) {
				continue
			}
			skill := resolveCentralSkill(registry, declarations[name], ScopeProject, origin)
			skill.Access = registry.Profiles[profileName].Access.Effective()
			state.Skills = append(state.Skills, skill)
		}
	}
	for index, direct := range manifest.Direct {
		if _, exists := selected[direct.Name]; exists || contains(manifest.Preserve, direct.Name) {
			continue
		}
		skill := resolveDirectSkill(registry, direct)
		if IsLocalSource(direct.Source) {
			localPath, err := resolveLocalSourcePath(projectRoot, direct.Source)
			if err != nil {
				return DesiredState{}, &ValidationErrors{Issues: []Issue{{
					Code: IssueInvalidSource, Path: fmt.Sprintf("manifest.direct[%d].source", index), Message: err.Error(),
				}}}
			}
			skill.LocalPath = localPath
		}
		state.Skills = append(state.Skills, skill)
	}
	sortDesiredSkills(state.Skills)
	return state, nil
}

func declarationByName(registry Registry, name string) SkillDeclaration {
	for _, declaration := range registry.Skills {
		if declaration.Name == name {
			return declaration
		}
	}
	return SkillDeclaration{Name: name}
}

func resolveCentralSkill(registry Registry, declaration SkillDeclaration, scope Scope, origin string) DesiredSkill {
	source := registry.Sources[declaration.Source]
	return DesiredSkill{
		Access:    AccessPublic,
		Name:      declaration.Name,
		SourceID:  declaration.Source,
		Source:    source.Location,
		Scope:     scope,
		Origin:    origin,
		Manager:   declaration.Manager,
		Mode:      declaration.Mode,
		Workflow:  declaration.Workflow,
		FullDepth: declaration.FullDepth,
		Targets:   effectiveTargets(registry, declaration.Name),
		// Manual and workflow entries never own copies, so their records never
		// need an identity migration.
		FormerSourceIdentities: formerIdentitiesFor(source, declaration.Manager),
	}
}

func formerIdentitiesFor(source Source, manager Manager) []string {
	if manager != ManagerSkillsCLI || len(source.FormerIdentities) == 0 {
		return nil
	}
	return append([]string(nil), source.FormerIdentities...)
}

func resolveDirectSkill(registry Registry, direct DirectSkill) DesiredSkill {
	return DesiredSkill{
		Access:    direct.Access.Effective(),
		Name:      direct.Name,
		Source:    direct.Source,
		Scope:     ScopeProject,
		Origin:    "direct",
		Manager:   ManagerSkillsCLI,
		Mode:      ModeCopy,
		FullDepth: direct.FullDepth,
		Targets:   copyTargets(registry.Defaults.Targets),
	}
}

func effectiveTargets(registry Registry, name string) []Target {
	if targets, ok := registry.TargetExceptions[name]; ok {
		return copyTargets(targets)
	}
	return copyTargets(registry.Defaults.Targets)
}

func sortDesiredSkills(skills []DesiredSkill) {
	sort.Slice(skills, func(i, j int) bool {
		if skills[i].Name != skills[j].Name {
			return skills[i].Name < skills[j].Name
		}
		return skills[i].Origin < skills[j].Origin
	})
	for index := range skills {
		skills[index].Targets = copyTargets(skills[index].Targets)
		skills[index].FormerSourceIdentities = copyStrings(skills[index].FormerSourceIdentities)
	}
}

func copyStrings(values []string) []string {
	if values == nil {
		return nil
	}
	return append([]string(nil), values...)
}

func collisionError(origin, name, previous string) error {
	return &ValidationErrors{Issues: []Issue{{
		Code:    IssueCollision,
		Path:    fmt.Sprintf("desired.%s", name),
		Message: fmt.Sprintf("%s collides with %s", origin, previous),
	}}}
}

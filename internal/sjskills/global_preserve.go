package sjskills

import (
	"fmt"
	"slices"

	"github.com/BurntSushi/toml"
)

// GlobalPreserve excludes a machine-local placement from global management.
// It never creates a skill or supplies ownership evidence.
type GlobalPreserve struct {
	Name   string `json:"name"`
	Target Target `json:"target"`
}

type localConfig struct {
	profiles  []string
	preserves []GlobalPreserve
}

// ReadGlobalProfiles reads only the machine selection, before any sources are
// staged. InspectGlobal reads it again alongside the installation evidence.
func ReadGlobalProfiles(home string) ([]string, error) {
	layout, err := LayoutForGlobal(home)
	if err != nil {
		return nil, err
	}
	layout, err = canonicalGlobalLayout(layout)
	if err != nil {
		return nil, err
	}
	config, err := readLocalConfig(layout)
	return config.profiles, err
}

func readLocalConfig(layout GlobalLayout) (localConfig, error) {
	const path = LocalConfigRelativePath
	probe := proveInspectionPath(layout.Home, layout.LocalConfigPath)
	if !probe.exists && !probe.unsafe {
		return localConfig{}, nil
	}
	if probe.unsafe || probe.info == nil || !probe.info.Mode().IsRegular() {
		return localConfig{}, &Issue{Code: IssuePathEscape, Path: path, Message: "expected a regular file without symlinks in its path"}
	}
	data, err := readBoundedInspectionFile(layout.LocalConfigPath, 64<<10)
	if err != nil {
		return localConfig{}, &Issue{Code: IssueUnavailable, Path: path, Message: "cannot read local configuration (64 KiB maximum)"}
	}
	var config struct {
		Profiles []string `toml:"profiles"`
		Preserve []struct {
			Name    string   `toml:"name"`
			Targets []Target `toml:"targets"`
		} `toml:"preserve"`
	}
	meta, err := toml.Decode(string(data), &config)
	if err != nil {
		return localConfig{}, decodeIssue(path, err)
	}
	if len(meta.Undecoded()) != 0 {
		return localConfig{}, &Issue{Code: IssueUnknownField, Path: path, Message: "expected profiles and [[preserve]] with name and targets"}
	}
	var issues []Issue
	validateNamesList(path+".profiles", config.Profiles, &issues)
	if err := newValidationErrors(issues); err != nil {
		return localConfig{}, err
	}
	var result []GlobalPreserve
	seen := make(map[GlobalPreserve]bool)
	for i, entry := range config.Preserve {
		field := fmt.Sprintf("%s.preserve[%d]", path, i)
		if !isPortableName(entry.Name) {
			return localConfig{}, &Issue{Code: IssueInvalidName, Path: field, Message: "expected a portable skill name"}
		}
		if len(entry.Targets) == 0 {
			return localConfig{}, &Issue{Code: IssueEmptySelection, Path: field, Message: "specify at least one target"}
		}
		for _, target := range entry.Targets {
			p := GlobalPreserve{Name: entry.Name, Target: target}
			if _, ok := supportedTargets[target]; !ok {
				return localConfig{}, &Issue{Code: IssueInvalidTarget, Path: field, Message: "targets must be .agents or .claude"}
			}
			if target == TargetClaude && entry.Name == "synced" {
				return localConfig{}, &Issue{Code: IssueCollision, Path: field, Message: "synced belongs to Claude"}
			}
			if seen[p] {
				return localConfig{}, &Issue{Code: IssueDuplicate, Path: field, Message: "duplicate preserved placement"}
			}
			seen[p] = true
			result = append(result, p)
		}
	}
	slices.SortFunc(result, func(a, b GlobalPreserve) int {
		return compareUTF16(projectPlacementKey(a.Target, a.Name), projectPlacementKey(b.Target, b.Name))
	})
	return localConfig{profiles: copyStrings(config.Profiles), preserves: result}, nil
}

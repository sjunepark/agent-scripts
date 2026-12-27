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

func readGlobalPreserves(layout GlobalLayout) ([]GlobalPreserve, error) {
	const path = globalLocalConfigRelativePath
	probe := proveInspectionPath(layout.Home, layout.LocalConfigPath)
	if !probe.exists && !probe.unsafe {
		return nil, nil
	}
	if probe.unsafe || probe.info == nil || !probe.info.Mode().IsRegular() {
		return nil, &Issue{Code: IssuePathEscape, Path: path, Message: "expected a regular file without symlinks in its path"}
	}
	data, err := readBoundedInspectionFile(layout.LocalConfigPath, 64<<10)
	if err != nil {
		return nil, &Issue{Code: IssueUnavailable, Path: path, Message: "cannot read local configuration (64 KiB maximum)"}
	}
	var config struct {
		Preserve []struct {
			Name    string   `toml:"name"`
			Targets []Target `toml:"targets"`
		} `toml:"preserve"`
	}
	meta, err := toml.Decode(string(data), &config)
	if err != nil {
		return nil, decodeIssue(path, err)
	}
	if len(meta.Undecoded()) != 0 {
		return nil, &Issue{Code: IssueUnknownField, Path: path, Message: "expected only [[preserve]] with name and targets"}
	}
	var result []GlobalPreserve
	seen := make(map[GlobalPreserve]bool)
	for i, entry := range config.Preserve {
		field := fmt.Sprintf("%s.preserve[%d]", path, i)
		if !isPortableName(entry.Name) {
			return nil, &Issue{Code: IssueInvalidName, Path: field, Message: "expected a portable skill name"}
		}
		if len(entry.Targets) == 0 {
			return nil, &Issue{Code: IssueEmptySelection, Path: field, Message: "specify at least one target"}
		}
		for _, target := range entry.Targets {
			p := GlobalPreserve{Name: entry.Name, Target: target}
			if _, ok := supportedTargets[target]; !ok {
				return nil, &Issue{Code: IssueInvalidTarget, Path: field, Message: "targets must be .agents or .claude"}
			}
			if target == TargetClaude && entry.Name == "synced" {
				return nil, &Issue{Code: IssueCollision, Path: field, Message: "synced belongs to Claude"}
			}
			if seen[p] {
				return nil, &Issue{Code: IssueDuplicate, Path: field, Message: "duplicate preserved placement"}
			}
			seen[p] = true
			result = append(result, p)
		}
	}
	slices.SortFunc(result, func(a, b GlobalPreserve) int {
		return compareUTF16(projectPlacementKey(a.Target, a.Name), projectPlacementKey(b.Target, b.Name))
	})
	return result, nil
}

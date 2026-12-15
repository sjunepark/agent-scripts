package main

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/sjunepark/agent-scripts/internal/sjskills"
)

func syncRoots(home string) ([]string, error) {
	path := filepath.Join(home, ".config", "sjskills", "roots.txt")
	info, err := os.Lstat(path)
	if err != nil {
		return nil, fmt.Errorf("supply --root or configure sync roots: %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s must be a regular file", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("%s must contain UTF-8 paths", path)
	}
	var roots []string
	for _, line := range strings.Split(strings.TrimPrefix(string(data), "\uFEFF"), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			roots = append(roots, line)
		}
	}
	if len(roots) == 0 {
		return nil, fmt.Errorf("no sync roots listed in %s", path)
	}
	return roots, nil
}

// WalkDir skips symlinks inside the tree, but links in the path to the
// starting directory would otherwise be followed before the walk begins.
func checkSyncRoot(root string) error {
	if !filepath.IsAbs(root) {
		return fmt.Errorf("sync root must be absolute: %q", root)
	}
	for path := root; ; path = filepath.Dir(path) {
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return fmt.Errorf("sync root requires a directory without links: %s", path)
		}
		if path == filepath.Dir(path) {
			return nil
		}
	}
}

func skipSyncDir(name string) bool {
	switch strings.ToLower(name) {
	case "node_modules", "vendor", "target", "dist", "build", "__pycache__", "venv", "fixtures", "testdata", "rollback":
		return true
	}
	return strings.HasPrefix(name, ".")
}

func discoverSyncProjects(ctx context.Context, home string, roots []string) ([]string, error) {
	homeInfo, err := os.Stat(home)
	if err != nil {
		return nil, err
	}
	if len(roots) == 0 {
		roots, err = syncRoots(home)
		if err != nil {
			return nil, err
		}
	}
	var projects []string
	var seen []fs.FileInfo
	for _, root := range roots {
		root = filepath.Clean(root)
		if err := checkSyncRoot(root); err != nil {
			return nil, err
		}
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			if entry.Name() != sjskills.ManifestFileName {
				if path != root && entry.IsDir() && skipSyncDir(entry.Name()) {
					return fs.SkipDir
				}
				return nil
			}
			if !entry.Type().IsRegular() {
				return fmt.Errorf("expected a regular manifest: %s", path)
			}
			// A directory may have been replaced after WalkDir listed it.
			parent := filepath.Dir(path)
			dir, err := filepath.EvalSymlinks(parent)
			if err != nil {
				return err
			}
			if err := checkSyncRoot(parent); err != nil {
				return err
			}
			if !strings.EqualFold(parent, dir) {
				return fmt.Errorf("project path changed during discovery: %s", path)
			}
			info, err := os.Stat(dir)
			if err != nil {
				return err
			}
			if os.SameFile(info, homeInfo) {
				return fmt.Errorf("cannot sync the global home as a project: %s", dir)
			}
			// Also deduplicate case aliases on case-insensitive volumes.
			for _, previous := range seen {
				if os.SameFile(info, previous) {
					return nil
				}
			}
			seen = append(seen, info)
			projects = append(projects, dir)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	if len(projects) == 0 {
		return nil, fmt.Errorf("no %s found in sync roots", sjskills.ManifestFileName)
	}
	slices.Sort(projects)
	return projects, nil
}

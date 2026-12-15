package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func syncTempDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func writeSyncFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestDiscoverSyncProjects(t *testing.T) {
	home := syncTempDir(t)
	root := filepath.Join(home, "100 Valuation")
	child := filepath.Join(root, "00 ARCHIVED", "한글")
	for _, dir := range []string{root, child} {
		writeSyncFile(t, filepath.Join(dir, "sjskills.toml"), "")
	}
	for _, name := range []string{".agents", ".claude", ".sjskills", ".git", "node_modules", "vendor", "target", "dist", "build", "__pycache__", "venv", "fixtures", "testdata", "ROLLBACK"} {
		writeSyncFile(t, filepath.Join(root, name, "sample", "sjskills.toml"), "")
	}
	config := filepath.Join(home, ".config", "sjskills", "roots.txt")
	writeSyncFile(t, config, "\uFEFF"+child+"\r\n\r\n"+root+"\r\n"+child+"\r\n")
	got, err := discoverSyncProjects(context.Background(), home, nil)
	if err != nil || !slices.Equal(got, []string{root, child}) {
		t.Fatalf("configured projects = %v, %v", got, err)
	}
	got, err = discoverSyncProjects(context.Background(), home, []string{child})
	if err != nil || !slices.Equal(got, []string{child}) {
		t.Fatalf("explicit projects = %v, %v", got, err)
	}
}

func TestDiscoverSyncProjectsFailsClosed(t *testing.T) {
	parent := syncTempDir(t)
	home := filepath.Join(parent, "home")
	root := filepath.Join(home, "project")
	manifest := filepath.Join(root, "sjskills.toml")
	writeSyncFile(t, manifest, "")
	check := func(roots ...string) {
		t.Helper()
		if got, err := discoverSyncProjects(context.Background(), home, roots); err == nil || len(got) != 0 {
			t.Fatalf("expected discovery failure for %v, got %v, %v", roots, got, err)
		}
	}
	check()
	for _, content := range []string{"\n  \r\n", "relative", "\xff"} {
		writeSyncFile(t, filepath.Join(home, ".config", "sjskills", "roots.txt"), content)
		check()
	}
	check("relative")
	check(manifest)
	check(syncTempDir(t))
	check(root, filepath.Join(home, "missing"))
	writeSyncFile(t, filepath.Join(home, "sjskills.toml"), "")
	check(parent)
	if err := os.MkdirAll(filepath.Join(root, "child", "sjskills.toml"), 0o700); err != nil {
		t.Fatal(err)
	}
	check(root)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := discoverSyncProjects(ctx, home, []string{root}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation = %v", err)
	}
}

func TestDiscoverSyncProjectsSkipsLinks(t *testing.T) {
	home := syncTempDir(t)
	root := filepath.Join(home, "trusted")
	outside := filepath.Join(home, "outside")
	writeSyncFile(t, filepath.Join(root, "sjskills.toml"), "")
	writeSyncFile(t, filepath.Join(outside, "sample", "sjskills.toml"), "")
	link := filepath.Join(root, "link")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	got, err := discoverSyncProjects(context.Background(), home, []string{root})
	if err != nil || !slices.Equal(got, []string{root}) {
		t.Fatalf("projects = %v, %v", got, err)
	}
	for _, path := range []string{link, filepath.Join(link, "sample")} {
		if _, err := discoverSyncProjects(context.Background(), home, []string{path}); err == nil {
			t.Fatalf("accepted linked root %s", path)
		}
	}
}

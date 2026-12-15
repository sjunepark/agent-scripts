package sjskills

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

var (
	testObjectKey    = strings.Repeat("a", 64)
	testObjectCommit = strings.Repeat("b", 40)
	testObjectTree   = strings.Repeat("c", 64)
)

func cachedFixture(t *testing.T) (*contentCache, string, TreeHash) {
	t.Helper()
	t.Setenv("SJSKILLS_CACHE_DIR", t.TempDir())
	cache := openContentCache()
	if cache == nil {
		t.Fatal("cache unavailable")
	}
	src := t.TempDir()
	if err := os.MkdirAll(filepath.Join(src, "bin", "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "bin", "run"), []byte("private content"), 0o755); err != nil {
		t.Fatal(err)
	}
	hash, err := HashSkillTree(src)
	if err != nil {
		t.Fatal(err)
	}
	cache.save(testObjectKey, testObjectCommit, testObjectTree, src, hash, MaterializerLimits{})
	return cache, src, hash
}

func TestContentCacheVerifiedStage(t *testing.T) {
	_, src, hash := cachedFixture(t)
	cache := openContentCache()
	value, ok := cache.load(testObjectKey, MaterializerLimits{})
	if !ok || value.Hash != hash || value.Commit != testObjectCommit || value.Tree != testObjectTree {
		t.Fatal("verified object not available after reopening cache")
	}
	dest := filepath.Join(t.TempDir(), "stage")
	if err := value.stage(dest, MaterializerLimits{}); err != nil {
		t.Fatal(err)
	}
	got, err := HashSkillTree(dest)
	if err != nil || got != hash {
		t.Fatalf("staged tree mismatch: %v", err)
	}
	before, err := os.Stat(filepath.Join(src, "bin", "run"))
	if err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(filepath.Join(dest, "bin", "run"))
	if err != nil || before.Mode() != after.Mode() || os.SameFile(before, after) {
		t.Fatalf("file mode or isolation mismatch: %v", err)
	}
	if err := value.stage(dest, MaterializerLimits{}); err == nil {
		t.Fatal("accepted an existing destination")
	}
	if got, err := HashSkillTree(dest); err != nil || got != hash {
		t.Fatal("altered preexisting destination")
	}
}

func TestContentCacheCorruptAndSwapped(t *testing.T) {
	cache, _, _ := cachedFixture(t)
	path := filepath.Join(cache.objects, testObjectKey+".bin")
	data, err := os.ReadFile(path)
	if err != nil || bytes.Contains(data, []byte("private content")) || bytes.Contains(data, []byte(testObjectCommit)) {
		t.Fatalf("expected sealed bundle: %v", err)
	}
	other := strings.Repeat("d", 64)
	if err := os.WriteFile(filepath.Join(cache.objects, other+".bin"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, ok := cache.load(other, MaterializerLimits{}); ok {
		t.Fatal("accepted swapped object")
	}
	data[len(data)/2] ^= 1
	for _, bad := range [][]byte{data, data[:8], nil} {
		if err := os.WriteFile(path, bad, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, ok := cache.load(testObjectKey, MaterializerLimits{}); ok {
			t.Fatal("accepted damaged object")
		}
	}
}

func TestContentCacheRejectsInvalidTree(t *testing.T) {
	cache, _, _ := cachedFixture(t)
	for _, limit := range []MaterializerLimits{{MaxTreeDepth: 1}, {MaxTreeBytes: 2}, {MaxTreeEntries: 1}} {
		if _, ok := cache.load(testObjectKey, limit); ok {
			t.Fatal("cache bypassed tighter tree limits")
		}
	}
	dest := filepath.Join(t.TempDir(), "stage")
	for _, name := range []string{"../outside", "/outside", "./outside", ".", "a/../outside"} {
		value, ok := cache.load(testObjectKey, MaterializerLimits{})
		if !ok {
			t.Fatal("missing object")
		}
		value.Entries[1].Path = name
		if err := value.stage(dest, MaterializerLimits{}); err == nil {
			t.Errorf("accepted unsafe path %q", name)
		}
	}
	value, _ := cache.load(testObjectKey, MaterializerLimits{})
	value.Hash.Digest = strings.Repeat("0", 64)
	if err := value.stage(dest, MaterializerLimits{}); err == nil {
		t.Fatal("accepted a wrong hash")
	}
	if _, err := os.Lstat(dest); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("left partial staging")
	}
}

func TestContentCacheUnavailable(t *testing.T) {
	t.Setenv("SJSKILLS_CACHE_DIR", "relative")
	cache := openContentCache()
	if cache != nil {
		t.Fatal("accepted relative cache root")
	}
	cache.save(testObjectKey, testObjectCommit, "", t.TempDir(), TreeHash{}, MaterializerLimits{})
	if _, ok := cache.load(testObjectKey, MaterializerLimits{}); ok {
		t.Fatal("unavailable cache hit")
	}
}

func TestContentCacheRejectsLinks(t *testing.T) {
	cache, src, hash := cachedFixture(t)
	target := filepath.Join(src, "bin", "run")
	if err := os.Symlink(target, filepath.Join(src, "link")); err != nil {
		t.Skipf("no symlink support: %v", err)
	}
	other := strings.Repeat("d", 64)
	cache.save(other, testObjectCommit, "", src, hash, MaterializerLimits{})
	if _, ok := cache.load(other, MaterializerLimits{}); ok {
		t.Fatal("cached linked tree")
	}
	object := filepath.Join(cache.objects, testObjectKey+".bin")
	if err := os.Rename(object, object+".old"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(object+".old", object); err != nil {
		t.Fatal(err)
	}
	if _, ok := cache.load(testObjectKey, MaterializerLimits{}); ok {
		t.Fatal("followed object symlink")
	}
}

func TestContentCacheRequiresPrivateKey(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows uses directory ACLs")
	}
	cachedFixture(t)
	if err := os.Chmod(filepath.Join(os.Getenv("SJSKILLS_CACHE_DIR"), "sources", "content-v1.key"), 0o644); err != nil {
		t.Fatal(err)
	}
	if openContentCache() != nil {
		t.Fatal("accepted world-readable cache key")
	}
}

func TestContentCacheConcurrentWrites(t *testing.T) {
	cache, src, hash := cachedFixture(t)
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			commit := strings.Repeat(string(rune('0'+i)), 40)
			cache.save(testObjectKey, commit, "", src, hash, MaterializerLimits{})
			if v, ok := cache.load(testObjectKey, MaterializerLimits{}); ok && v.Hash != hash {
				t.Error("partial object published")
			}
		}()
	}
	wg.Wait()
	if v, ok := cache.load(testObjectKey, MaterializerLimits{}); !ok || v.Hash != hash || v.Tree != "" {
		t.Fatal("no complete cached object")
	}
}

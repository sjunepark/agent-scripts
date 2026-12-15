package sjskills

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Limit the whole encoded object independently of the materializer's larger
// tree budget. Large or unusual skills still work through ordinary staging.
const maxContentObjectBytes = 16 << 20

// A cache hit supplies only the expected bytes. The caller still establishes
// the remote revision and the reconciler still inspects each local placement.
type contentCache struct {
	objects string
	seal    cipher.AEAD
}

type cachedSkill struct {
	Commit, Tree string
	Hash         TreeHash
	Entries      []cachedEntry
}

type cachedEntry struct {
	Path string
	Mode fs.FileMode
	Data []byte
}

func openContentCache() *contentCache {
	sources, err := disposableCacheDirectory("", "sources")
	if err != nil || !privateCacheDir(sources) {
		return nil
	}
	objects, err := disposableCacheDirectory("", "objects")
	if err != nil || !privateCacheDir(objects) {
		return nil
	}
	key, err := cacheEncryptionKey(sources)
	if err != nil || len(key) != 32 {
		return nil
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil
	}
	seal, err := cipher.NewGCM(block)
	if err != nil {
		return nil
	}
	return &contentCache{objects: objects, seal: seal}
}

func privateCacheDir(dir string) bool {
	info, err := os.Lstat(dir)
	return err == nil && info.IsDir() && info.Mode()&os.ModeSymlink == 0 &&
		(runtime.GOOS == "windows" || info.Mode().Perm()&0o077 == 0)
}

// The per-user cache directory is the trust boundary. Bind the revision,
// hash, modes and bytes together so editing or swapping individual object
// files cannot substitute a different skill. Losing the key just causes misses.
func cacheEncryptionKey(dir string) ([]byte, error) {
	const name = "content-v1.key"
	path := filepath.Join(dir, name)
	if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
		unlock, err := lockStatusPath(path + ".lock")
		if err != nil {
			return nil, err
		}
		defer unlock()
		if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
			key := make([]byte, 32)
			if _, err := rand.Read(key); err != nil {
				return nil, err
			}
			if err := writeRegistryCacheFile(dir, name, key); err != nil {
				return nil, err
			}
		}
	}
	info, err := os.Lstat(path)
	if err != nil || info.Size() != 32 || !validApplyPrivateFileMode(info.Mode()) {
		return nil, os.ErrInvalid
	}
	return readDisposableFile(path, 32)
}

func (c *contentCache) load(key string, limits MaterializerLimits) (cachedSkill, bool) {
	if c == nil || !lowercaseDigestPattern.MatchString(key) || !privateCacheDir(c.objects) {
		return cachedSkill{}, false
	}
	data, err := readDisposableFile(filepath.Join(c.objects, key+".bin"), maxContentObjectBytes)
	n := c.seal.NonceSize()
	if err != nil || len(data) < n+c.seal.Overhead() {
		return cachedSkill{}, false
	}
	payload, err := c.seal.Open(nil, data[:n], data[n:], []byte(key))
	var v cachedSkill
	if err != nil || json.Unmarshal(payload, &v) != nil || !v.valid(normalizedLimits(limits)) {
		return cachedSkill{}, false
	}
	return v, true
}

func (v cachedSkill) valid(limits MaterializerLimits) bool {
	if !fullGitCommit.MatchString(v.Commit) ||
		(v.Tree != "" && !lowercaseDigestPattern.MatchString(v.Tree)) ||
		v.Hash.Algorithm != TreeHashAlgorithmSHA256V3 || !lowercaseDigestPattern.MatchString(v.Hash.Digest) ||
		len(v.Entries) == 0 || len(v.Entries)-1 > limits.MaxTreeEntries ||
		v.Entries[0].Path != "." || !v.Entries[0].Mode.IsDir() {
		return false
	}
	remaining := limits.MaxTreeBytes
	for i, entry := range v.Entries {
		if entry.Mode & ^(fs.ModeDir|fs.ModePerm) != 0 || entry.Mode.IsDir() && len(entry.Data) != 0 {
			return false
		}
		if i > 0 && (entry.Path == "." || strings.Count(entry.Path, "/") >= limits.MaxTreeDepth) {
			return false
		}
		if _, err := filepath.Localize(entry.Path); err != nil {
			return false
		}
		remaining -= int64(len(entry.Data))
		if remaining < 0 {
			return false
		}
	}
	return true
}

func (c *contentCache) save(key, commit, tree, sourceDir string, hash TreeHash, limits MaterializerLimits) {
	if c == nil || !lowercaseDigestPattern.MatchString(key) || validateStagingTreeRoot(sourceDir) != nil {
		return
	}
	limits = normalizedLimits(limits)
	v := cachedSkill{Commit: commit, Tree: tree, Hash: hash}
	remaining := int64(maxContentObjectBytes)
	err := filepath.WalkDir(sourceDir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || len(v.Entries) > limits.MaxTreeEntries {
			return os.ErrInvalid
		}
		rel, err := filepath.Rel(sourceDir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		remaining -= int64(len(rel))
		if remaining < 0 || strings.Count(rel, "/") >= limits.MaxTreeDepth {
			return os.ErrInvalid
		}
		info, err := entry.Info()
		if err != nil || !info.IsDir() && !info.Mode().IsRegular() {
			return os.ErrInvalid
		}
		item := cachedEntry{Path: rel, Mode: info.Mode()}
		if info.Mode().IsRegular() {
			item.Data, err = readDisposableFile(path, min(remaining, limits.MaxTreeBytes))
			if err != nil {
				return err
			}
			remaining -= int64(len(item.Data))
		}
		v.Entries = append(v.Entries, item)
		return nil
	})
	if err != nil || !v.valid(limits) {
		return
	}
	payload, err := json.Marshal(v)
	nonce := make([]byte, c.seal.NonceSize())
	if err != nil || len(payload)+len(nonce)+c.seal.Overhead() > maxContentObjectBytes {
		return
	}
	if _, err := rand.Read(nonce); err != nil || !privateCacheDir(c.objects) {
		return
	}
	data := c.seal.Seal(nonce, nonce, payload, []byte(key))
	_ = writeRegistryCacheFile(c.objects, key+".bin", data)
}

// Stage only into a fresh directory under the materializer's private root.
// WalkDir records parents first. Never create missing ancestors implicitly.
func (v cachedSkill) stage(destination string, limits MaterializerLimits) error {
	if !v.valid(normalizedLimits(limits)) || validateStagingTreeRoot(filepath.Dir(destination)) != nil {
		return os.ErrInvalid
	}
	if err := os.Mkdir(destination, 0o700); err != nil {
		return err
	}
	complete := false
	defer func() {
		if !complete {
			_ = os.RemoveAll(destination)
		}
	}()
	for _, entry := range v.Entries[1:] {
		path := filepath.Join(destination, filepath.FromSlash(entry.Path))
		if err := validateNoSymlinkPath(destination, path); err != nil {
			return err
		}
		if entry.Mode.IsDir() {
			if err := os.Mkdir(path, 0o700); err != nil {
				return err
			}
			continue
		}
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err != nil {
			return err
		}
		_, err = f.Write(entry.Data)
		if err := errors.Join(err, f.Close()); err != nil {
			return err
		}
	}
	// Restore exact permissions after creating children, independent of umask.
	for i := len(v.Entries) - 1; i >= 0; i-- {
		entry := v.Entries[i]
		if err := os.Chmod(filepath.Join(destination, filepath.FromSlash(entry.Path)), entry.Mode.Perm()); err != nil {
			return err
		}
	}
	if digest, err := hashSkillTree(destination, limits); err != nil || digest != v.Hash {
		return os.ErrInvalid
	}
	complete = true
	return nil
}

package sjskills

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// sourceRevision only recognizes immutable public commits, HEAD and exact
// branches. Leave tags and other source forms to the normal discovery path.
func (m *Materializer) sourceRevision(ctx context.Context, root string, skill DesiredSkill) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	repo, err := githubRepository(skill.Source)
	if err != nil {
		return "", err
	}
	ref, _ := githubSourcePath(skill.Source)
	if fullGitCommit.MatchString(ref) {
		if skill.Access == AccessGitHubAuthenticated {
			return "", errors.New("authenticated commit pins require fresh access")
		}
		return strings.ToLower(ref), nil
	}
	name := "HEAD"
	if ref != "" {
		name = "refs/heads/" + ref
	}
	if skill.Access != AccessGitHubAuthenticated {
		return publicRevision(ctx, RegistrySource{}, repo, name)
	}
	g, err := m.authenticatedGit(root, repo)
	if err != nil {
		return "", err
	}
	// ls-remote otherwise reads the invoking project's repository config.
	g.env = append(g.env, "GIT_CEILING_DIRECTORIES="+filepath.Dir(root))
	data, err := m.runGit(ctx, g, "authenticated revision lookup failed", "-C", root, "ls-remote", "--exit-code", "--", g.remote, name)
	if err != nil {
		return "", err
	}
	// Git matches patterns at slash boundaries. Accept an exact match only.
	for _, line := range strings.Split(string(data), "\n") {
		commit, advertised, ok := strings.Cut(line, "\t")
		if ok && advertised == name && registryCommitPattern.MatchString(commit) {
			return commit, nil
		}
	}
	return "", errors.New("authenticated revision was not advertised")
}

func publicRevision(ctx context.Context, s RegistrySource, repo, ref string) (string, error) {
	url := "https://github.com/" + repo + ".git/info/refs?service=git-upload-pack"
	data, kind, err := s.get(ctx, url, maxRefAdvertisement, "source revision lookup")
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err != nil {
		return "", err
	}
	if kind != "application/x-git-upload-pack-advertisement" {
		return "", errors.New("unexpected source ref advertisement")
	}
	return parseRefAdvertisement(data, ref)
}

// sourceTree compares a changed commit to a previous checkout without
// downloading the repository's blobs or checking out a working tree.
func (m *Materializer) sourceTree(ctx context.Context, root string, skill DesiredSkill, commit string) (string, error) {
	if !registryCommitPattern.MatchString(commit) {
		return "", errors.New("invalid source revision")
	}
	g, err := m.githubGit(root, skill)
	if err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp(root, "trees-")
	if err != nil {
		return "", errors.New("cannot prepare tree probe")
	}
	const failure = "source tree retrieval failed"
	if _, err := m.runGit(ctx, g, failure, "init", "--template=", "--", dir); err != nil {
		return "", err
	}
	if _, err := m.runGit(ctx, g, failure, "-C", dir, "fetch", "--filter=blob:none", "--depth=1", "--no-tags", "--no-recurse-submodules", "--", g.remote, commit); err != nil {
		return "", err
	}
	_, sub := githubSourcePath(skill.Source)
	return m.treeFingerprint(ctx, root, dir, sub, commit)
}

// checkoutTree records the same fingerprint directly from the initial
// checkout. The checkout path points to the selected source subdirectory.
func (m *Materializer) checkoutTree(ctx context.Context, root string, skill DesiredSkill, checkoutSubpath, commit string) (string, error) {
	if _, err := githubRepository(skill.Source); err != nil {
		return "", err
	}
	_, sub := githubSourcePath(skill.Source)
	dir := checkoutSubpath
	for p := sub; p != "" && p != "."; p = path.Dir(p) {
		dir = filepath.Dir(dir)
	}
	if !pathWithin(root, dir) || filepath.Join(dir, filepath.FromSlash(sub)) != checkoutSubpath || !registryCommitPattern.MatchString(commit) {
		return "", errors.New("invalid source checkout")
	}
	return m.treeFingerprint(ctx, root, dir, sub, commit)
}

// Ancestor .gitattributes can affect checkout bytes even when the selected
// tree has not changed. Include their Git object IDs and modes in the digest.
func (m *Materializer) treeFingerprint(ctx context.Context, root, dir, sub, commit string) (string, error) {
	git, err := m.lookPath("git")
	if err != nil {
		return "", errors.New("git unavailable for tree probe")
	}
	env := credentialEnvironment(m.baseEnv, root, m.platform)
	// Metadata inspection must stay local even in a partial repository.
	for i, kv := range env {
		if strings.HasPrefix(kv, "GIT_ALLOW_PROTOCOL=") {
			env[i] = "GIT_ALLOW_PROTOCOL="
		}
	}
	g := githubGit{executable: git, env: env}
	args := []string{"-C", dir, "ls-tree", "--full-tree", "-z", commit, "--"}
	if sub != "" {
		args = append(args, sub)
		for p := sub; p != "."; p = path.Dir(p) {
			args = append(args, path.Join(path.Dir(p), ".gitattributes"))
		}
	}
	listing, err := m.runGit(ctx, g, "reading Git tree failed", args...)
	if err != nil {
		return "", err
	}
	if sub != "" {
		found := false
		for _, entry := range bytes.Split(listing, []byte{0}) {
			header, name, ok := strings.Cut(string(entry), "\t")
			if ok && name == sub {
				hash, tree := strings.CutPrefix(header, "040000 tree ")
				found = tree && registryCommitPattern.MatchString(hash)
				break
			}
		}
		if !found {
			return "", errors.New("Git source is not a directory")
		}
	}
	sum := sha256.Sum256(listing)
	return hex.EncodeToString(sum[:]), nil
}

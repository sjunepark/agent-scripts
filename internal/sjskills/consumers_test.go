package sjskills

import (
	"flag"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

var consumerManifests []string

func init() {
	flag.Func("consumer-manifest", "additional absolute sjskills.toml path to check", func(path string) error {
		consumerManifests = append(consumerManifests, path)
		return nil
	})
}

// Use the candidate registry here. Parser and resolver unit tests use a frozen
// fixture and cannot catch a new overlap between live profiles and consumers.
func TestConsumerManifests(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	registry, err := ReadRegistry(filepath.Join(root, "skill-registry.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range append([]string{filepath.Join(root, "sjskills.toml")}, consumerManifests...) {
		m, err := ReadManifest(path)
		if err == nil {
			err = checkConsumer(registry, m, filepath.Dir(path))
		}
		if err != nil {
			t.Errorf("%s: %v", path, err)
		}
	}

	// Exercise common combinations even when private checkouts are unavailable.
	for _, profiles := range [][]string{{"dev", "go", "rust"}, {"dev", "kicpa"}, {"kicpa", "kicpa-private"}} {
		if err := checkConsumer(registry, Manifest{Version: ManifestVersion, Profiles: profiles}, root); err != nil {
			t.Errorf("profiles %v: %v", profiles, err)
		}
	}
}

func checkConsumer(registry Registry, manifest Manifest, root string) error {
	if _, err := ResolveProject(registry, manifest, root); err != nil {
		return err
	}
	// Direct names normally resolve without looking inside the remote source.
	// Only this catalog can be checked offline against the candidate revision.
	ownRepo, err := githubRepository(registry.Sources["agent-scripts"].Location)
	if err != nil {
		return err
	}
	for _, direct := range manifest.Direct {
		repo, err := githubRepository(direct.Source)
		if err != nil || !strings.EqualFold(repo, ownRepo) {
			continue
		}
		if declarationByName(registry, direct.Name).Source != "agent-scripts" {
			return fmt.Errorf("%q is absent from the agent-scripts catalog", direct.Name)
		}
	}
	return nil
}

func TestConsumerValidation(t *testing.T) {
	reg := fixtureRegistry(t)
	root := t.TempDir()
	for _, test := range []struct {
		name, source string
		valid        bool
	}{
		{"explore-repo", "sjunepark/agent-scripts", true},
		{"no-such-skill", "sjunepark/agent-scripts", false},
		{"no-such-skill", "https://github.com/sjunepark/agent-scripts/tree/main/skills", false},
		{"no-such-skill", "example/external", true},
		{reg.Global.Baseline[0], "example/external", false},
	} {
		m := Manifest{Version: ManifestVersion, Direct: []DirectSkill{{Name: test.name, Source: test.source}}}
		err := checkConsumer(reg, m, root)
		if (err == nil) != test.valid {
			t.Errorf("%s from %s: valid=%v, got %v", test.name, test.source, test.valid, err)
		}
	}
}

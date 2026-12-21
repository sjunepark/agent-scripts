// Controlled native Git/gh boundary for authentication acceptance tests.
// Unknown commands fail; this fixture never forwards network operations.
package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const token = "sjskills-sentinel-credential-never-log"

func fail() { os.Exit(7) }

// canonicalCommandConfig reports whether the only command-scope Git
// configuration is sjskills' pinned checkout configuration, with host config
// and attribute files excluded; anything inherited from the caller (such as
// an untrusted credential helper) must be dropped.
func canonicalCommandConfig() bool {
	want := [][2]string{{"core.autocrlf", "false"}, {"core.eol", "lf"}, {"core.symlinks", "false"}}
	if os.Getenv("GIT_CONFIG_NOSYSTEM") != "1" || os.Getenv("GIT_ATTR_NOSYSTEM") != "1" || os.Getenv("GIT_CONFIG_PARAMETERS") != "" || os.Getenv("GIT_CONFIG_COUNT") != fmt.Sprint(len(want)) {
		return false
	}
	for i, entry := range want {
		value, ok := os.LookupEnv(fmt.Sprintf("GIT_CONFIG_VALUE_%d", i))
		if os.Getenv(fmt.Sprintf("GIT_CONFIG_KEY_%d", i)) != entry[0] || !ok || value != entry[1] {
			return false
		}
	}
	return true
}

func main() {
	name := strings.TrimSuffix(filepath.Base(os.Args[0]), ".exe")
	if name == "git" && len(os.Args) == 2 && os.Args[1] == "version" {
		// sjskills preflight requires Git 2.31 for GIT_CONFIG_COUNT. The probe
		// is not a fetch or auth process, so it is not logged.
		fmt.Println("git version 2.45.1")
		return
	}
	if os.Getenv("SJSKILLS_FAKE_GITHUB_LOG") != "" {
		f, e := os.OpenFile(os.Getenv("SJSKILLS_FAKE_GITHUB_LOG"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
		if e != nil {
			fail()
		}
		fmt.Fprintln(f, name)
		f.Close()
	}
	switch name {
	case "gh":
		request, err := io.ReadAll(os.Stdin)
		if err != nil || string(request) != "protocol=https\nhost=github.com\npath=fixture/private.git\n\n" {
			fail()
		}
		if strings.Join(os.Args[1:], " ") != "auth git-credential get" {
			fail()
		}
		if os.Getenv("SJSKILLS_EXPECT_TOKEN") == "1" {
			if os.Getenv("GH_TOKEN") != token || os.Getenv("GH_CONFIG_DIR") != filepath.Join(os.Getenv("HOME"), ".gh-auth") {
				fail()
			}
		} else if os.Getenv("GH_CONFIG_DIR") != os.Getenv("SJSKILLS_EXPECT_GH_CONFIG") {
			fail()
		}
		if os.Getenv("HOME") == os.Getenv("SJSKILLS_ORIGINAL_HOME") {
			fail()
		}
		if os.Getenv("GH_DEBUG") != "" || os.Getenv("GIT_TRACE") != "" {
			fail()
		}
		if os.Getenv("SJSKILLS_FAKE_AUTH_BLOCK") == "1" {
			deadline := time.Now().Add(8 * time.Second)
			for time.Now().Before(deadline) {
				_ = os.WriteFile(os.Getenv("SJSKILLS_FAKE_AUTH_HEARTBEAT"), []byte(fmt.Sprint(time.Now().UnixNano())), 0600)
				time.Sleep(20 * time.Millisecond)
			}
			fail()
		}
		fmt.Fprintln(os.Stderr, token) // Must never reach any diagnostic channel.
		if os.Getenv("SJSKILLS_FAKE_AUTH_FAIL") == "1" {
			fail()
		}
		if os.Getenv("SJSKILLS_FAKE_AUTH_OVERSIZE") == "1" {
			fmt.Print(strings.Repeat("x", 128*1024))
			return
		}
		fmt.Printf("protocol=https\nhost=github.com\nusername=fixture\npassword=%s\n\n", token)
	case "git":
		args := os.Args[1:]
		index := -1
		for i, a := range args {
			if a == "clone" || a == "init" || a == "fetch" || a == "checkout" {
				index = i
				break
			}
		}
		if index < 0 || len(args) < 2 || os.Getenv("GIT_ALLOW_PROTOCOL") != "https" || !canonicalCommandConfig() || os.Getenv("GIT_TRACE") != "" {
			fail()
		}
		if !strings.Contains(strings.Join(args[:index], " "), "credential.helper=!") {
			publicGit(args, index)
			return
		}
		joined := strings.Join(args[:index], " ")
		for _, want := range []string{"credential.helper=", "credential.useHttpPath=true", "http.followRedirects=false", "submodule.recurse=false", "core.hooksPath="} {
			if !strings.Contains(joined, want) {
				fail()
			}
		}
		operation := args[index]
		realGit := os.Getenv("SJSKILLS_REAL_GIT")
		if !filepath.IsAbs(realGit) {
			fail()
		}
		if operation == "init" || operation == "checkout" {
			cmd := exec.Command(realGit, args...)
			cmd.Env = os.Environ()
			if err := cmd.Run(); err != nil {
				fail()
			}
			return
		}
		remote := args[len(args)-2]
		if remote != "https://github.com/fixture/private.git" {
			fail()
		}
		runCredential := func(host, path string) ([]byte, error) {
			ca := append(append([]string{}, args[:index]...), "credential", "fill")
			cmd := exec.Command(realGit, ca...)
			cmd.Env = os.Environ()
			cmd.Stdin = strings.NewReader("protocol=https\nhost=" + host + "\npath=" + path + "\n\n")
			return cmd.Output()
		}
		for _, request := range [][2]string{{"evil.invalid", "fixture/private.git"}, {"github.com", "fixture/other.git"}} {
			out, err := runCredential(request[0], request[1])
			if err == nil || strings.Contains(string(out), token) {
				fail()
			}
		}
		out, err := runCredential("github.com", "fixture/private.git")
		if err != nil || !strings.Contains(string(out), "password="+token) {
			fmt.Fprintln(os.Stderr, token)
			fail()
		}
		cloneArgs := append([]string{}, args...)
		cloneArgs[len(cloneArgs)-2] = os.Getenv("SJSKILLS_GIT_FIXTURE")
		cmd := exec.Command(realGit, cloneArgs...)
		env := []string{}
		for _, e := range os.Environ() {
			if !strings.HasPrefix(e, "GIT_ALLOW_PROTOCOL=") {
				env = append(env, e)
			}
		}
		cmd.Env = append(env, "GIT_ALLOW_PROTOCOL=file")
		if err := cmd.Run(); err != nil {
			fail()
		}
	default:
		fail()
	}
}

// publicGit models an anonymous, commit-pinned fetch of the published
// agent-scripts source. The checkout holds only a marker; fake bunx generates
// the skill content it would otherwise download.
func publicGit(args []string, index int) {
	joined := strings.Join(args[:index], " ")
	for _, want := range []string{"credential.helper=", "http.followRedirects=false", "submodule.recurse=false", "core.hooksPath="} {
		if !strings.Contains(joined, want) {
			fail()
		}
	}
	switch args[index] {
	case "init":
		if err := os.MkdirAll(args[len(args)-1], 0o700); err != nil {
			fail()
		}
	case "fetch":
		clone, remote, commit := args[index-1], args[len(args)-2], args[len(args)-1]
		if remote != "https://github.com/sjunepark/agent-scripts.git" || len(commit) != 40 || os.Getenv("SJSKILLS_FAKE_PUBLIC_FETCH_FAIL") == "1" {
			fail()
		}
		skills := filepath.Join(clone, "skills")
		if err := os.MkdirAll(skills, 0o700); err != nil {
			fail()
		}
		if err := os.WriteFile(filepath.Join(skills, ".fake-public"), []byte(commit), 0o600); err != nil {
			fail()
		}
	case "checkout":
	default:
		fail()
	}
}

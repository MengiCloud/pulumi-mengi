package mengi

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// scripts/next-version.sh chooses each release's version, and the release
// workflow refuses a pushed tag that differs from it. It runs here in a new
// repository holding only the files it reads, so that tags and commits can
// be made freely.
func TestNextVersion(t *testing.T) {
	repo := t.TempDir()
	for _, file := range []string{
		"scripts/next-version.sh",
		"scripts/release/check-later-releases.sh",
		"provider/go.mod",
		"provider/go.sum",
		"provider/cmd/pulumi-resource-mengi/schema.json",
	} {
		copyFile(t, filepath.Join("..", file), filepath.Join(repo, file))
	}
	git := func(args ...string) {
		t.Helper()
		run(t, repo, "git", append([]string{"-c", "user.name=test", "-c", "user.email=test@example.com",
			"-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"}, args...)...)
	}
	commit := func(message string) {
		t.Helper()
		git("add", "-A")
		git("commit", "--no-verify", "--allow-empty", "-q", "-m", message)
	}
	next := func(want string) string {
		t.Helper()
		cmd := exec.Command("scripts/next-version.sh")
		cmd.Dir = repo
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		if err := cmd.Run(); err != nil {
			t.Fatalf("next-version.sh: %v\n%s", err, stderr.String())
		}
		if got := strings.TrimSpace(stdout.String()); got != want {
			t.Errorf("next-version.sh = %q, want %q\n%s", got, want, stderr.String())
		}
		return stderr.String()
	}

	git("init", "-q")
	commit("first")
	next("v0.1.0")

	// A tag on HEAD is the release being checked: the version comes from
	// the one before it.
	git("tag", "v0.1.0")
	git("tag", "sdk/v0.1.0")
	next("v0.1.0")

	commit("no change to the schema")
	next("v0.1.1")

	schemaFile := filepath.Join(repo, "provider/cmd/pulumi-resource-mengi/schema.json")
	editSchema(t, schemaFile, func(s map[string]any) {
		secret := lookup(s, "resources", "mengi:index/secret:Secret").(map[string]any)
		for _, key := range []string{"inputProperties", "properties"} {
			secret[key].(map[string]any)["note"] = map[string]any{"type": "string"}
		}
	})
	commit("an optional input")
	if changes := next("v0.1.1"); !strings.Contains(changes, "compatible: resource mengi:index/secret:Secret: note: added") {
		t.Errorf("changes do not name the new input:\n%s", changes)
	}

	editSchema(t, schemaFile, func(s map[string]any) {
		secret := lookup(s, "resources", "mengi:index/secret:Secret").(map[string]any)
		for _, key := range []string{"inputProperties", "properties"} {
			delete(secret[key].(map[string]any), "valueWoVersion")
		}
	})
	commit("an input removed")
	next("v0.2.0")

	git("tag", "v1.0.0", "HEAD~2")
	git("tag", "sdk/v1.0.0", "HEAD~2")
	if changes := next("v2.0.0"); !strings.Contains(changes, "breaking: resource mengi:index/secret:Secret: valueWoVersion: removed") {
		t.Errorf("changes do not name the removed input:\n%s", changes)
	}

	// Not a release version, and a vX.Y.Z tag without its sdk/ tag, which
	// the release workflow refused or did not finish: both ignored.
	git("tag", "v1.9.0-rc.1", "HEAD~1")
	git("tag", "v3.0.0", "HEAD~1")
	next("v2.0.0")

	// The in-lock guard refuses a completed later release: a vX.Y.Z tag
	// with its sdk/vX.Y.Z tag on the same commit, not merged into HEAD. An
	// unpaired sdk/v* ref is not a completed release and must not block one.
	laterRelease := func(wantErr, notWant string) {
		t.Helper()
		cmd := exec.Command("scripts/release/check-later-releases.sh")
		cmd.Dir = repo
		var out bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &out
		err := cmd.Run()
		if wantErr == "" && err != nil {
			t.Errorf("check-later-releases.sh: %v\n%s", err, out.String())
		}
		if wantErr != "" && (err == nil || !strings.Contains(out.String(), wantErr)) {
			t.Errorf("check-later-releases.sh = %v\n%s, want an error naming %s", err, out.String(), wantErr)
		}
		if notWant != "" && strings.Contains(out.String(), notWant) {
			t.Errorf("check-later-releases.sh output %q names %s, want it ignored", out.String(), notWant)
		}
	}
	git("checkout", "-q", "-b", "later", "HEAD~1")
	commit("a later commit")
	git("tag", "sdk/v9.9.9")
	git("tag", "v9.9.9")
	// A prerelease pair is not a completed release either.
	git("tag", "sdk/v9.9.9-rc.1")
	git("tag", "v9.9.9-rc.1")
	git("checkout", "-q", "-")
	laterRelease("v9.9.9", "rc.1")
	git("tag", "-d", "v9.9.9")
	laterRelease("", "")

	// A shallow clone has not the tags of earlier commits.
	shallow := filepath.Join(t.TempDir(), "shallow")
	git("clone", "-q", "--depth", "1", "file://"+repo, shallow)
	cmd := exec.Command("scripts/next-version.sh")
	cmd.Dir = shallow
	if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "shallow") {
		t.Errorf("next-version.sh in a shallow clone: %v\n%s; want it refused", err, out)
	}
}

func run(t *testing.T, dir, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, out)
	}
}

func copyFile(t *testing.T, from, to string) {
	t.Helper()
	info, err := os.Stat(from)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(from)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(to, raw, info.Mode()); err != nil {
		t.Fatal(err)
	}
}

func editSchema(t *testing.T, path string, edit func(map[string]any)) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var s map[string]any
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatal(err)
	}
	edit(s)
	if raw, err = json.MarshalIndent(s, "", "    "); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

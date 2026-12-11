package changelog

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/markwharton/plankit/internal/cli"
	"github.com/markwharton/plankit/internal/config"
	"github.com/markwharton/plankit/internal/git"
	"github.com/markwharton/plankit/internal/version"
)

func fixedNow(t *testing.T) {
	t.Helper()
	old := now
	now = func() time.Time { return time.Date(2026, 9, 5, 12, 0, 0, 0, time.UTC) }
	t.Cleanup(func() { now = old })
}

// repo builds a working clone with a bare origin: baseline v0.0.0 on
// main (pushed), a develop branch (pushed), .pk.json committed with
// guard on main and release.branch main.
func repo(t *testing.T, mutate func(*config.PkConfig)) string {
	t.Helper()
	bare := filepath.Join(t.TempDir(), "origin.git")
	if _, err := git.Exec(t.TempDir(), "init", "-q", "--bare", "-b", "main", bare); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	mustGit(t, dir, "init", "-q", "-b", "main")
	mustGit(t, dir, "config", "user.email", "t@t")
	mustGit(t, dir, "config", "user.name", "t")
	mustGit(t, dir, "remote", "add", "origin", bare)

	cfg := config.Default("main")
	if mutate != nil {
		mutate(cfg)
	}
	if err := config.Write(dir, cfg); err != nil {
		t.Fatal(err)
	}
	writeF(t, dir, "a.txt", "a\n")
	mustGit(t, dir, "add", ".")
	mustGit(t, dir, "commit", "-q", "-m", "chore: scaffold")
	mustGit(t, dir, "tag", "v0.0.0")
	mustGit(t, dir, "push", "-q", "-u", "origin", "main", "--tags")
	mustGit(t, dir, "switch", "-q", "-c", "develop")
	mustGit(t, dir, "push", "-q", "-u", "origin", "develop")
	return dir
}

func mustGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	if _, err := git.Exec(dir, args...); err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
}

func writeF(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// commit makes a conventional commit touching a throwaway file.
func commit(t *testing.T, dir, message string) {
	t.Helper()
	writeF(t, dir, "work.txt", message+"\n")
	mustGit(t, dir, "add", ".")
	mustGit(t, dir, "commit", "-q", "-m", message)
}

func runCL(t *testing.T, dir string, args ...string) (int, string, string) {
	t.Helper()
	var out, errw bytes.Buffer
	argv := append([]string{"pk", "changelog", "--project-dir", dir}, args...)
	code := cli.RunIO(argv, []*cli.Command{Cmd}, nil, &out, &errw)
	return code, out.String(), errw.String()
}

func headSubject(t *testing.T, dir string) string {
	t.Helper()
	s, err := git.Exec(dir, "log", "-1", "--format=%s")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestGeneratesSectionCommitsWithTrailer(t *testing.T) {
	fixedNow(t)
	dir := repo(t, nil)
	commit(t, dir, "feat: add the widget")
	commit(t, dir, "fix: stop the leak")
	commit(t, dir, "plan: hidden entry [skip ci]")
	commit(t, dir, "not a conventional commit")

	code, out, errw := runCL(t, dir)
	if code != cli.ExitOK {
		t.Fatalf("exit %d\nstderr: %s", code, errw)
	}
	if out != "" {
		t.Fatalf("stdout should be empty on commit path, got %q", out)
	}

	cl, err := os.ReadFile(filepath.Join(dir, "CHANGELOG.md"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(cl)
	for _, want := range []string{
		"# Changelog",
		"## [v0.1.0] - 2026-09-05",
		"### Added",
		"- add the widget (",
		"### Fixed",
		"- stop the leak (",
		"/compare/v0.0.0...v0.1.0",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("CHANGELOG missing %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, "hidden entry") {
		t.Error("hidden plan type leaked into the changelog")
	}

	if got := headSubject(t, dir); got != "chore: release v0.1.0" {
		t.Fatalf("subject = %q", got)
	}
	if _, tag, err := ReadReleaseTagTrailer(dir); err != nil || tag != "v0.1.0" {
		t.Fatalf("trailer = %q err=%v", tag, err)
	}
}

func TestBumpInference(t *testing.T) {
	cases := []struct {
		subject string
		body    string
		want    string
	}{
		{"fix: patch it", "", "v0.0.1"},
		{"feat: minor it", "", "v0.1.0"},
		{"feat!: break it", "", "v1.0.0"},
		{"refactor: quiet change", "BREAKING CHANGE: the api moved", "v1.0.0"},
	}
	for _, tc := range cases {
		fixedNow(t)
		dir := repo(t, nil)
		writeF(t, dir, "work.txt", tc.subject)
		mustGit(t, dir, "add", ".")
		args := []string{"commit", "-q", "-m", tc.subject}
		if tc.body != "" {
			args = append(args, "-m", tc.body)
		}
		mustGit(t, dir, args...)
		code, _, errw := runCL(t, dir)
		if code != cli.ExitOK {
			t.Fatalf("%s: exit %d: %s", tc.subject, code, errw)
		}
		if _, tag, _ := ReadReleaseTagTrailer(dir); tag != tc.want {
			t.Errorf("%s: tag = %q, want %q", tc.subject, tag, tc.want)
		}
	}
}

func TestBumpOverrideAndValidation(t *testing.T) {
	dir := repo(t, nil)
	commit(t, dir, "feat: would be minor")
	code, _, errw := runCL(t, dir, "--bump", "major")
	if code != cli.ExitOK {
		t.Fatal("override failed")
	}
	if _, tag, _ := ReadReleaseTagTrailer(dir); tag != "v1.0.0" {
		t.Fatalf("tag = %q", tag)
	}
	// The run names the override next to the bump it replaced.
	if !strings.Contains(errw, "Generating v1.0.0 (--bump major; the commits infer minor)") {
		t.Fatalf("override not named: %q", errw)
	}
	// An override equal to the inference is not an override.
	dir3 := repo(t, nil)
	commit(t, dir3, "feat: minor either way")
	if _, _, errw := runCL(t, dir3, "--dry-run", "--bump", "minor"); !strings.Contains(errw, "Generating v0.1.0\n") || strings.Contains(errw, "infer") {
		t.Fatalf("same-level bump should print plainly: %q", errw)
	}

	dir2 := repo(t, nil)
	commit(t, dir2, "fix: x")
	code, _, errw = runCL(t, dir2, "--bump", "huge")
	if code != cli.ExitUsage || !strings.Contains(errw, "invalid --bump") {
		t.Fatalf("code=%d errw=%q", code, errw)
	}
}

func TestDryRunPrintsSectionToStdout(t *testing.T) {
	fixedNow(t)
	dir := repo(t, nil)
	commit(t, dir, "feat: preview me")
	writeF(t, dir, "dirty.txt", "dirty is fine in dry-run\n")

	code, out, _ := runCL(t, dir, "--dry-run")
	if code != cli.ExitOK {
		t.Fatalf("exit %d", code)
	}
	if !strings.HasPrefix(out, "## [v0.1.0] - 2026-09-05") || !strings.Contains(out, "- preview me (") {
		t.Fatalf("stdout = %q", out)
	}
	if headSubject(t, dir) != "feat: preview me" {
		t.Fatal("dry-run committed")
	}
}

func TestRefusals(t *testing.T) {
	// Dirty tree.
	dir := repo(t, nil)
	commit(t, dir, "feat: x")
	writeF(t, dir, "dirty.txt", "x\n")
	if code, _, errw := runCL(t, dir); code != cli.ExitState || !strings.Contains(errw, "not clean") {
		t.Fatalf("dirty: code=%d errw=%q", code, errw)
	}

	// Protected branch.
	dir = repo(t, nil)
	mustGit(t, dir, "switch", "-q", "main")
	if code, _, errw := runCL(t, dir); code != cli.ExitState || !strings.Contains(errw, "protected branch") {
		t.Fatalf("protected: code=%d errw=%q", code, errw)
	}

	// Branch not on origin.
	dir = repo(t, nil)
	mustGit(t, dir, "switch", "-q", "-c", "local-only")
	commit(t, dir, "feat: x")
	if code, _, errw := runCL(t, dir); code != cli.ExitState || !strings.Contains(errw, "does not exist on origin") {
		t.Fatalf("no-origin: code=%d errw=%q", code, errw)
	}

	// Unconfigured.
	dir = repo(t, nil)
	os.Remove(config.Path(dir))
	mustGit(t, dir, "add", "-u")
	mustGit(t, dir, "commit", "-q", "-m", "chore: drop config")
	if code, _, errw := runCL(t, dir); code != cli.ExitState || !strings.Contains(errw, "pk init") {
		t.Fatalf("unconfigured: code=%d errw=%q", code, errw)
	}

	// Pending trailer refuses a second run while HEAD is the release
	// commit (the guard is HEAD-only by design: committing past it means
	// you have moved on, and the stale trailer is release's problem).
	dir = repo(t, nil)
	commit(t, dir, "feat: x")
	runCL(t, dir)
	if code, _, errw := runCL(t, dir); code != cli.ExitState || !strings.Contains(errw, "already pending") {
		t.Fatalf("pending: code=%d errw=%q", code, errw)
	}
}

func TestExclude(t *testing.T) {
	dir := repo(t, nil)
	commit(t, dir, "feat: keep me")
	commit(t, dir, "feat: drop me")
	drop, _ := git.Exec(dir, "log", "-1", "--format=%h")

	code, _, errw := runCL(t, dir, "--exclude", drop+",deadbeef")
	if code != cli.ExitOK {
		t.Fatalf("exit %d: %s", code, errw)
	}
	if !strings.Contains(errw, "deadbeef did not match") {
		t.Fatalf("unmatched exclude should warn: %s", errw)
	}
	cl, _ := os.ReadFile(filepath.Join(dir, "CHANGELOG.md"))
	if strings.Contains(string(cl), "drop me") || !strings.Contains(string(cl), "keep me") {
		t.Fatalf("exclude not applied:\n%s", cl)
	}
}

func TestExcludeAffectsBump(t *testing.T) {
	dir := repo(t, nil)
	commit(t, dir, "fix: small")
	commit(t, dir, "feat: big")
	feat, _ := git.Exec(dir, "log", "-1", "--format=%h")
	runCL(t, dir, "--exclude", feat)
	if _, tag, _ := ReadReleaseTagTrailer(dir); tag != "v0.0.1" {
		t.Fatalf("bump should fall to patch after excluding the feat, got %q", tag)
	}
}

// TestInferBumpNamesTheDrivers pins what guard reads: the bump the
// commits call for and the commits that call for it, after --exclude.
func TestInferBumpNamesTheDrivers(t *testing.T) {
	dir := repo(t, nil)
	commit(t, dir, "fix: small")
	commit(t, dir, "feat(api): big")
	feat, _ := git.Exec(dir, "log", "-1", "--format=%h")

	got, err := InferBump(dir, nil)
	if err != nil || got.Bump != version.BumpMinor || len(got.Drivers) != 1 || got.Drivers[0].Subject() != "feat(api): big" || got.Drivers[0].Hash != feat {
		t.Fatalf("minor with the feat as driver, got %+v, %v", got, err)
	}
	got, err = InferBump(dir, []string{feat})
	if err != nil || got.Bump != version.BumpPatch || len(got.Drivers) != 0 {
		t.Fatalf("excluding the feat falls to patch with no drivers, got %+v, %v", got, err)
	}

	commit(t, dir, "refactor!: drop the v1 keys")
	got, err = InferBump(dir, nil)
	if err != nil || got.Bump != version.BumpMajor || len(got.Drivers) != 1 || got.Drivers[0].Subject() != "refactor!: drop the v1 keys" {
		t.Fatalf("major with the breaking commit as driver, got %+v, %v", got, err)
	}

	// Nothing conventional since the tag: nothing to infer from.
	empty := repo(t, nil)
	mustGit(t, empty, "commit", "-q", "--allow-empty", "-m", "not conventional")
	if _, err := InferBump(empty, nil); !errors.Is(err, ErrNoCommits) {
		t.Fatalf("want ErrNoCommits, got %v", err)
	}

	// No tag at all: the first release covers everything, so the
	// scaffold commit infers a patch.
	untagged := repo(t, nil)
	mustGit(t, untagged, "tag", "-d", "v0.0.0")
	if got, err := InferBump(untagged, nil); err != nil || got.Bump != version.BumpPatch {
		t.Fatalf("first release infers from the whole history, got %+v, %v", got, err)
	}
}

func TestVersionFileSplicePreservesFormatting(t *testing.T) {
	dir := repo(t, func(c *config.PkConfig) {
		c.Changelog.VersionFiles = []config.VersionFile{{Path: "pkg.json", Type: "json"}}
	})
	original := "{\n    \"name\":   \"demo\",\n    \"version\": \"0.0.0\",\n    \"keep\":  [1, 2]\n}\n"
	writeF(t, dir, "pkg.json", original)
	mustGit(t, dir, "add", ".")
	mustGit(t, dir, "commit", "-q", "-m", "chore: add pkg.json")
	commit(t, dir, "feat: bump me")

	if code, _, errw := runCL(t, dir); code != cli.ExitOK {
		t.Fatalf("exit %d: %s", code, errw)
	}
	got, _ := os.ReadFile(filepath.Join(dir, "pkg.json"))
	want := strings.Replace(original, `"0.0.0"`, `"0.1.0"`, 1)
	if string(got) != want {
		t.Fatalf("splice broke formatting:\n%q\nwant\n%q", got, want)
	}
}

func TestSubjectEscaping(t *testing.T) {
	dir := repo(t, nil)
	commit(t, dir, "feat: use <T> & `a<b` safely")
	runCL(t, dir)
	cl, _ := os.ReadFile(filepath.Join(dir, "CHANGELOG.md"))
	if !strings.Contains(string(cl), "use &lt;T> & `a<b` safely") {
		t.Fatalf("escaping wrong:\n%s", cl)
	}
}

// An & is escaped only where GFM would decode it as a character
// reference; anywhere else it is left as the author wrote it.
func TestAmpersandIsEscapedOnlyWhereItOpensAReference(t *testing.T) {
	cases := map[string]string{
		"quotes & subshells":      "quotes & subshells",
		"R&D and a && b":          "R&D and a && b",
		"trailing &":              "trailing &",
		"show &copy; literally":   "show &amp;copy; literally",
		"show &#38; and &#x26;":   "show &amp;#38; and &amp;#x26;",
		"already &amp; escaped":   "already &amp;amp; escaped",
		"not an entity &foo;":     "not an entity &foo;",
		"&MadeUpEntity; stays":    "&MadeUpEntity; stays",
		"no semicolon &copy":      "no semicolon &copy",
		"a &semi colon; apart":    "a &semi colon; apart",
		"in `a & b` code, & out":  "in `a & b` code, & out",
		"in `&copy;` code":        "in `&copy;` code",
		"both <T> and &lt; there": "both &lt;T> and &amp;lt; there",
	}
	for in, want := range cases {
		if got := escapeSubject(in); got != want {
			t.Errorf("escapeSubject(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSecondReleaseInsertsAboveFirst(t *testing.T) {
	dir := repo(t, nil)
	commit(t, dir, "feat: one")
	runCL(t, dir)
	// Simulate the first release completing so the pending guard clears
	// and the next range starts at the release commit.
	mustGit(t, dir, "tag", "v0.1.0")
	commit(t, dir, "fix: two")
	if code, _, errw := runCL(t, dir); code != cli.ExitOK {
		t.Fatalf("exit %d: %s", code, errw)
	}
	cl, _ := os.ReadFile(filepath.Join(dir, "CHANGELOG.md"))
	s := string(cl)
	if strings.Index(s, "## [v0.1.1]") > strings.Index(s, "## [v0.1.0]") {
		t.Fatalf("new section should sit above the old:\n%s", s)
	}
	if !strings.Contains(s, "/compare/v0.1.0...v0.1.1") {
		t.Fatalf("compare link should span the previous tag:\n%s", s)
	}
}

func TestHooksReceiveVersion(t *testing.T) {
	dir := repo(t, func(c *config.PkConfig) {
		c.Changelog.Hooks.PostVersion = "printf %s \"$VERSION\" > post.txt"
		c.Changelog.Hooks.PreCommit = "printf %s \"$VERSION\" > pre.txt && git add pre.txt post.txt"
	})
	commit(t, dir, "feat: hooked")
	if code, _, errw := runCL(t, dir); code != cli.ExitOK {
		t.Fatalf("exit %d: %s", code, errw)
	}
	for _, f := range []string{"post.txt", "pre.txt"} {
		got, err := os.ReadFile(filepath.Join(dir, f))
		if err != nil || string(got) != "0.1.0" {
			t.Fatalf("%s = %q err=%v", f, got, err)
		}
	}
	if clean, _ := git.Clean(dir); !clean {
		t.Fatal("hook outputs should be committed")
	}
}

func TestFailingHookAborts(t *testing.T) {
	dir := repo(t, func(c *config.PkConfig) {
		c.Changelog.Hooks.PostVersion = "exit 7"
	})
	commit(t, dir, "feat: x")
	code, _, errw := runCL(t, dir)
	if code != cli.ExitState || !strings.Contains(errw, "postVersion hook failed") {
		t.Fatalf("code=%d errw=%q", code, errw)
	}
	if headSubject(t, dir) != "feat: x" {
		t.Fatal("failed hook must not commit")
	}
	if status, _ := git.Exec(dir, "status", "--porcelain"); status != "" {
		t.Fatalf("a failed hook must leave the tree clean, got:\n%s", status)
	}
	if !strings.Contains(errw, "the tree is clean") {
		t.Fatalf("the error must say the tree is clean: %q", errw)
	}

	// The same after CHANGELOG.md is written: a failing preCommit hook
	// restores it too.
	dir = repo(t, func(c *config.PkConfig) {
		c.Changelog.Hooks.PreCommit = "exit 3"
	})
	commit(t, dir, "feat: y")
	if code, _, errw := runCL(t, dir); code != cli.ExitState || !strings.Contains(errw, "preCommit hook failed") {
		t.Fatalf("code=%d errw=%q", code, errw)
	}
	if status, _ := git.Exec(dir, "status", "--porcelain"); status != "" {
		t.Fatalf("preCommit failure must leave the tree clean, got:\n%s", status)
	}
}

// A refused release puts the whole tree back: what pk stamped, and what
// a hook edited or created before it failed.
func TestARefusedReleasePutsTheWholeTreeBack(t *testing.T) {
	dir := repo(t, func(c *config.PkConfig) {
		c.Changelog.Hooks.PreCommit = "echo edited >> a.txt && echo new > made.txt && exit 1"
	})
	commit(t, dir, "feat: x")
	code, _, errw := runCL(t, dir)
	if code != cli.ExitState || !strings.Contains(errw, "preCommit hook failed") || !strings.Contains(errw, "the tree is clean") {
		t.Fatalf("code=%d errw=%q", code, errw)
	}
	if status, _ := git.Exec(dir, "status", "--porcelain"); status != "" {
		t.Fatalf("a hook's own changes must go back too, got:\n%s", status)
	}

	// A version file that cannot be stamped: the one stamped before it
	// goes back as well.
	dir = repo(t, func(c *config.PkConfig) {
		c.Changelog.VersionFiles = []config.VersionFile{
			{Path: "one.json", Type: "json"},
			{Path: "missing.json", Type: "json"},
		}
	})
	writeF(t, dir, "one.json", "{\"version\": \"0.0.0\"}\n")
	commit(t, dir, "feat: y")
	code, _, errw = runCL(t, dir)
	if code != cli.ExitState || !strings.Contains(errw, "failed to update missing.json") || !strings.Contains(errw, "the tree is clean") {
		t.Fatalf("code=%d errw=%q", code, errw)
	}
	if status, _ := git.Exec(dir, "status", "--porcelain"); status != "" {
		t.Fatalf("the stamped version file must go back, got:\n%s", status)
	}
}

func TestUndo(t *testing.T) {
	dir := repo(t, nil)
	commit(t, dir, "feat: x")
	runCL(t, dir)
	if headSubject(t, dir) != "chore: release v0.1.0" {
		t.Fatal("setup failed")
	}

	code, _, errw := runCL(t, dir, "--undo")
	if code != cli.ExitOK {
		t.Fatalf("undo exit %d: %s", code, errw)
	}
	if headSubject(t, dir) != "feat: x" {
		t.Fatal("undo did not reset")
	}
	if _, err := os.Stat(filepath.Join(dir, "CHANGELOG.md")); !os.IsNotExist(err) {
		t.Fatal("undo should restore the tree (CHANGELOG.md gone)")
	}

	// Nothing to undo now.
	if code, _, errw := runCL(t, dir, "--undo"); code != cli.ExitState || !strings.Contains(errw, "cannot undo: no Release-Tag trailer on HEAD") {
		t.Fatalf("second undo: code=%d errw=%q", code, errw)
	}

	// A pushed release commit refuses to undo.
	runCL(t, dir)
	mustGit(t, dir, "push", "-q", "origin", "develop")
	if code, _, errw := runCL(t, dir, "--undo"); code != cli.ExitState || !strings.Contains(errw, "cannot undo: the release commit is also on remotes/origin/develop") {
		t.Fatalf("pushed undo: code=%d errw=%q", code, errw)
	}
}

// --undo with --dry-run makes the same checks and changes nothing.
func TestUndoWithDryRunChangesNothing(t *testing.T) {
	dir := repo(t, nil)
	commit(t, dir, "feat: x")
	runCL(t, dir)

	code, _, errw := runCL(t, dir, "--undo", "--dry-run")
	if code != cli.ExitOK || !strings.Contains(errw, "Would undo release commit v0.1.0") {
		t.Fatalf("exit %d: %s", code, errw)
	}
	if headSubject(t, dir) != "chore: release v0.1.0" {
		t.Fatalf("a dry run moved HEAD to %q", headSubject(t, dir))
	}

	// What a real undo refuses, the rehearsal refuses too.
	mustGit(t, dir, "push", "-q", "origin", "develop")
	if code, _, errw := runCL(t, dir, "--undo", "--dry-run"); code != cli.ExitState || !strings.Contains(errw, "cannot undo: the release commit is also on remotes/origin/develop") {
		t.Fatalf("pushed: code=%d errw=%q", code, errw)
	}
}

// TestUndoRefusesACommitSomethingElseHolds: undo removes the release
// commit from the current branch, so it refuses when a tag or another
// branch would keep a copy, and names what holds it.
func TestUndoRefusesACommitSomethingElseHolds(t *testing.T) {
	cases := []struct {
		name    string
		hold    []string
		refusal string
	}{
		{"a tag", []string{"tag", "v0.1.0"}, "cannot undo: the release commit is also on tags/v0.1.0"},
		{"another branch", []string{"branch", "-f", "main"}, "cannot undo: the release commit is also on heads/main"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := repo(t, nil)
			commit(t, dir, "feat: x")
			runCL(t, dir)
			mustGit(t, dir, tc.hold...)

			code, _, errw := runCL(t, dir, "--undo")
			if code != cli.ExitState || !strings.Contains(errw, tc.refusal) {
				t.Fatalf("code=%d errw=%q", code, errw)
			}
			if headSubject(t, dir) != "chore: release v0.1.0" {
				t.Fatal("the release commit was undone")
			}
		})
	}
}

// TestUndoRefusesADirtyTreeAndAllowsAStash: the dirty-tree refusal
// says to stash, so a stash made on the release commit must not count
// as something that holds it.
func TestUndoRefusesADirtyTreeAndAllowsAStash(t *testing.T) {
	dir := repo(t, nil)
	commit(t, dir, "feat: x")
	runCL(t, dir)
	writeF(t, dir, "a.txt", "edited\n")

	if code, _, errw := runCL(t, dir, "--undo"); code != cli.ExitState || !strings.Contains(errw, "cannot undo: working tree is not clean") {
		t.Fatalf("dirty undo: code=%d errw=%q", code, errw)
	}
	mustGit(t, dir, "stash", "-q")
	if code, _, errw := runCL(t, dir, "--undo"); code != cli.ExitOK {
		t.Fatalf("undo after stash: exit %d: %s", code, errw)
	}
	if headSubject(t, dir) != "feat: x" {
		t.Fatal("undo did not reset")
	}
}

func TestTrunkFlowRefusesNonDefaultBranch(t *testing.T) {
	dir := repo(t, func(c *config.PkConfig) {
		c.Release.Branch = ""
		c.Guard.Branches = nil
	})
	commit(t, dir, "feat: x")
	code, _, errw := runCL(t, dir) // on develop; origin default is main
	if code != cli.ExitState || !strings.Contains(errw, "trunk flow releases from the default branch") {
		t.Fatalf("code=%d errw=%q", code, errw)
	}
	// The hint lands the branch first, by whatever route the repository
	// uses; it never prescribes a local merge, which bypasses a PR.
	if !strings.Contains(errw, "land develop on main first (a pull request") || strings.Contains(errw, "git merge") {
		t.Fatalf("hint: %q", errw)
	}

	mustGit(t, dir, "switch", "-q", "main")
	mustGit(t, dir, "merge", "-q", "--ff-only", "develop")
	if code, _, errw := runCL(t, dir); code != cli.ExitOK {
		t.Fatalf("trunk flow on default branch: exit %d: %s", code, errw)
	}
}

// With no version tag anywhere, nothing has been released: the first
// release covers the whole history, root included, from an implied
// v0.0.0, and its entry links to the tag's commits.
func TestFirstReleaseCoversAllHistory(t *testing.T) {
	fixedNow(t)
	dir := repo(t, nil)
	mustGit(t, dir, "tag", "-d", "v0.0.0")
	mustGit(t, dir, "push", "-q", "--delete", "origin", "v0.0.0")
	commit(t, dir, "feat: first feature")

	code, out, errw := runCL(t, dir, "--dry-run")
	if code != cli.ExitOK {
		t.Fatalf("dry run exit %d: %s", code, errw)
	}
	if !strings.HasPrefix(errw, "No release yet: the first release covers all 2 commits\n") {
		t.Fatalf("stderr must open with the count:\n%s", errw)
	}
	if !strings.Contains(errw, "Generating v0.1.0") || !strings.Contains(out, "first feature") || !strings.Contains(out, "scaffold") {
		t.Fatalf("first release must be v0.1.0 over both commits:\n%s\n%s", errw, out)
	}

	if code, _, errw := runCL(t, dir); code != cli.ExitOK {
		t.Fatalf("exit %d: %s", code, errw)
	}
	cl, _ := os.ReadFile(filepath.Join(dir, "CHANGELOG.md"))
	if !strings.Contains(string(cl), "/commits/v0.1.0") || strings.Contains(string(cl), "/compare/") {
		t.Fatalf("a first release links its commits, not a compare:\n%s", cl)
	}
	if _, tag, _ := ReadReleaseTagTrailer(dir); tag != "v0.1.0" {
		t.Fatalf("trailer = %q", tag)
	}
}

// Origin has tags that the clone never fetched: that is not a first
// release, and the hint is to fetch.
// A clone that fetched only the working branch has no tags, as a cloud
// sandbox does. Origin's tags anchor the release, so changelog fetches
// them and measures from the latest rather than treating the clone as
// a first release.
func TestNoLocalTagsButOriginHasThem(t *testing.T) {
	fixedNow(t)
	dir := repo(t, nil)
	mustGit(t, dir, "tag", "-d", "v0.0.0")
	commit(t, dir, "feat: x")
	code, out, errw := runCL(t, dir, "--dry-run")
	if code != cli.ExitOK {
		t.Fatalf("code=%d errw=%q", code, errw)
	}
	if !strings.Contains(errw, "Read origin's tags without fetching: latest is v0.0.0") {
		t.Fatalf("errw = %q", errw)
	}
	if !strings.HasPrefix(out, "## [v0.1.0] - 2026-09-05") {
		t.Fatalf("stdout = %q", out)
	}
	if strings.Contains(errw, "first release") {
		t.Fatalf("measured as a first release: %q", errw)
	}
	if tags, _ := git.Exec(dir, "tag", "--list"); tags != "" {
		t.Fatalf("a dry run fetched tags: %q", tags) // a dry run writes nothing
	}
}

// TestADryRunRefusesAnOriginTagOnACommitTheCloneLacks: without a fetch the
// dry run cannot measure from it, so it says to fetch.
func TestADryRunRefusesAnOriginTagOnACommitTheCloneLacks(t *testing.T) {
	dir := repo(t, nil)
	bare, _ := git.Exec(dir, "remote", "get-url", "origin")
	other := t.TempDir()
	mustGit(t, other, "clone", "-q", bare, ".")
	mustGit(t, other, "config", "user.email", "t@t")
	mustGit(t, other, "config", "user.name", "t")
	mustGit(t, other, "commit", "-q", "--allow-empty", "-m", "feat: elsewhere")
	mustGit(t, other, "tag", "v0.5.0")
	mustGit(t, other, "push", "-q", "origin", "v0.5.0")
	mustGit(t, dir, "tag", "-d", "v0.0.0")
	commit(t, dir, "feat: x")
	code, _, errw := runCL(t, dir, "--dry-run")
	if code != cli.ExitState || !strings.Contains(errw, "v0.5.0") || !strings.Contains(errw, "git fetch --tags") {
		t.Fatalf("code=%d errw=%q", code, errw)
	}
	if tags, _ := git.Exec(dir, "tag", "--list"); tags != "" {
		t.Fatalf("a dry run fetched tags: %q", tags)
	}
}

// When the fetch itself fails and origin does have tags, changelog
// stops with the fetch error and the hint, never a made-up v0.0.0.
func TestNoLocalTagsAndFetchFails(t *testing.T) {
	dir := repo(t, nil)
	mustGit(t, dir, "tag", "-d", "v0.0.0")
	commit(t, dir, "feat: x")
	// Fetching into the checked-out branch is refused by git, so the
	// fetch fails while ls-remote still answers.
	mustGit(t, dir, "config", "remote.origin.fetch", "+refs/heads/*:refs/heads/*")
	code, _, errw := runCL(t, dir) // a real run fetches; a dry run reads origin's tags instead
	if code != cli.ExitState || !strings.Contains(errw, "git fetch failed") || !strings.Contains(errw, "git fetch --tags") {
		t.Fatalf("code=%d errw=%q", code, errw)
	}
	if headSubject(t, dir) != "feat: x" {
		t.Fatal("a refused run committed")
	}
}

// When there is nothing to list, the message says what was measured:
// the tag the range starts at and how many commits follow it.
func TestNothingToListSaysWhatWasMeasured(t *testing.T) {
	dir := repo(t, nil)
	if code, _, errw := runCL(t, dir, "--dry-run"); code != cli.ExitOK || !strings.Contains(errw, "No commits since v0.0.0\n") {
		t.Fatalf("tag on HEAD: code=%d errw=%q", code, errw)
	}
	commit(t, dir, "update stuff")
	commit(t, dir, "more stuff")
	if code, _, errw := runCL(t, dir, "--dry-run"); code != cli.ExitOK || !strings.Contains(errw, "2 commits since v0.0.0, none conventional\n") {
		t.Fatalf("untyped messages: code=%d errw=%q", code, errw)
	}
}

// sideTag leaves a newer version tag on a branch develop does not
// contain, the shape a rewritten history leaves behind.
func sideTag(t *testing.T, dir string) {
	t.Helper()
	mustGit(t, dir, "switch", "-q", "-c", "side", "v0.0.0")
	mustGit(t, dir, "commit", "-q", "--allow-empty", "-m", "fix: old line")
	mustGit(t, dir, "tag", "v0.0.1")
	mustGit(t, dir, "switch", "-q", "develop")
}

// The last tag must be in the branch's history; otherwise the entry
// would list that release's work again. Refused before anything is
// written, in dry run and real run alike.
func TestTagOutsideHistoryIsRefused(t *testing.T) {
	dir := repo(t, nil)
	commit(t, dir, "feat: new work")
	sideTag(t, dir)
	for _, args := range [][]string{{"--dry-run"}, {}} {
		code, _, errw := runCL(t, dir, args...)
		if code != cli.ExitState || !strings.Contains(errw, "the last tag, v0.0.1, is not in develop's history") {
			t.Fatalf("%v: code=%d errw=%q", args, code, errw)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "CHANGELOG.md")); !os.IsNotExist(err) {
		t.Fatal("refused, yet CHANGELOG.md was written")
	}
	mustGit(t, dir, "tag", "-d", "v0.0.1")
	if code, _, errw := runCL(t, dir, "--dry-run"); code != cli.ExitOK || !strings.Contains(errw, "Generating v0.1.0") {
		t.Fatalf("with the stray tag gone: code=%d errw=%q", code, errw)
	}
}

// A v-prefixed tag that is not a version is not a release: it neither
// anchors the range nor counts as the last tag, wherever it sits.
func TestANonVersionTagIsNotARelease(t *testing.T) {
	fixedNow(t)
	dir := repo(t, nil)
	commit(t, dir, "fix: new work")
	mustGit(t, dir, "switch", "-q", "-c", "side", "v0.0.0")
	mustGit(t, dir, "commit", "-q", "--allow-empty", "-m", "chore: elsewhere")
	mustGit(t, dir, "tag", "vnext")
	mustGit(t, dir, "switch", "-q", "develop")
	code, out, errw := runCL(t, dir, "--dry-run")
	if code != cli.ExitOK || !strings.HasPrefix(out, "## [v0.0.1] - 2026-09-05") {
		t.Fatalf("code=%d out=%q errw=%q", code, out, errw)
	}
}

// A release commit belongs on a branch: a detached HEAD is refused by
// name, and nothing is committed. A dry run writes nothing, so it still
// prints the section.
func TestDetachedHeadIsRefused(t *testing.T) {
	fixedNow(t)
	dir := repo(t, nil)
	commit(t, dir, "feat: x")
	mustGit(t, dir, "checkout", "-q", "--detach")
	code, _, errw := runCL(t, dir)
	if code != cli.ExitState || !strings.Contains(errw, "HEAD is detached") || !strings.Contains(errw, "git switch") {
		t.Fatalf("code=%d errw=%q", code, errw)
	}
	if headSubject(t, dir) != "feat: x" {
		t.Fatal("refused, yet a release commit was made")
	}
	if code, out, errw := runCL(t, dir, "--dry-run"); code != cli.ExitOK || !strings.HasPrefix(out, "## [v0.1.0] - 2026-09-05") {
		t.Fatalf("dry run: code=%d out=%q errw=%q", code, out, errw)
	}
}

// An origin that cannot be asked is the repository not being ready to
// release from: a precondition, with the way to look into it.
func TestAnOriginThatDoesNotAnswerIsAPrecondition(t *testing.T) {
	dir := repo(t, nil)
	commit(t, dir, "feat: x")
	mustGit(t, dir, "remote", "set-url", "origin", filepath.Join(t.TempDir(), "gone.git"))
	code, _, errw := runCL(t, dir)
	if code != cli.ExitState || !strings.Contains(errw, "origin did not answer") || !strings.Contains(errw, "git remote -v") {
		t.Fatalf("code=%d errw=%q", code, errw)
	}
	if headSubject(t, dir) != "feat: x" {
		t.Fatal("refused, yet a release commit was made")
	}
}

// Only a missing CHANGELOG.md starts a new changelog. One that is
// there and cannot be read is an error naming the read, never an empty
// changelog to write over.
func TestAChangelogThatIsThereMustBeReadable(t *testing.T) {
	dir := repo(t, nil)
	commit(t, dir, "feat: x")
	if err := os.Mkdir(filepath.Join(dir, "CHANGELOG.md"), 0o755); err != nil {
		t.Fatal(err)
	}
	code, _, errw := runCL(t, dir)
	if code == cli.ExitOK || !strings.Contains(errw, "failed to read CHANGELOG.md") {
		t.Fatalf("code=%d errw=%q", code, errw)
	}
}

// TestATrailerThatIsNotAVersionIsRefused: a Release-Tag commit whose
// trailer does not name a version is not a pending release that can be
// undone or released, so changelog refuses to commit another on top.
func TestATrailerThatIsNotAVersionIsRefused(t *testing.T) {
	dir := repo(t, nil)
	commit(t, dir, "feat: x")
	mustGit(t, dir, "commit", "-q", "--allow-empty", "-m", "chore: release by hand", "-m", "Release-Tag: banana")
	head, _ := git.Exec(dir, "rev-parse", "HEAD")
	code, _, errw := runCL(t, dir)
	if code != cli.ExitState || !strings.Contains(errw, "banana") || !strings.Contains(errw, "not a version") {
		t.Fatalf("code=%d errw=%q", code, errw)
	}
	if now, _ := git.Exec(dir, "rev-parse", "HEAD"); now != head {
		t.Fatal("changelog committed on top of the broken trailer")
	}
}

// TestAFailedTagFetchWithOriginSilentIsRefused: when the tag fetch fails
// and origin then does not answer ls-remote either, nothing says whether
// origin has tags, so the run refuses rather than measure a first release.
func TestAFailedTagFetchWithOriginSilentIsRefused(t *testing.T) {
	dir := repo(t, nil)
	mustGit(t, dir, "tag", "-d", "v0.0.0")
	commit(t, dir, "feat: x")
	mustGit(t, dir, "config", "remote.origin.fetch", "+refs/heads/*:refs/heads/*") // the fetch fails; see TestNoLocalTagsAndFetchFails
	was := lsRemoteTags
	lsRemoteTags = func(string) (string, error) { return "", fmt.Errorf("origin went away") }
	t.Cleanup(func() { lsRemoteTags = was })
	code, _, errw := runCL(t, dir)
	if code != cli.ExitState || strings.Contains(errw, "first release") {
		t.Fatalf("code=%d errw=%q", code, errw)
	}
	if headSubject(t, dir) != "feat: x" {
		t.Fatal("a refused run committed")
	}
}

// release runs pk changelog and tags the release it made, so the next
// run measures from it. It returns the run's stderr.
func release(t *testing.T, dir, tag string) string {
	t.Helper()
	code, _, errw := runCL(t, dir)
	if code != cli.ExitOK {
		t.Fatalf("releasing %s: exit %d: %s", tag, code, errw)
	}
	mustGit(t, dir, "tag", tag)
	return errw
}

func readCL(t *testing.T, dir string) string {
	t.Helper()
	cl, err := os.ReadFile(filepath.Join(dir, "CHANGELOG.md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(cl)
}

// linkLines returns CHANGELOG.md's reference definitions, in order.
func linkLines(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	for _, line := range strings.Split(readCL(t, dir), "\n") {
		if refLinkDefRegex.MatchString(line) {
			out = append(out, line)
		}
	}
	return out
}

// setLinks commits a policy file whose changelog.links is form.
func setLinks(t *testing.T, dir, form string) {
	t.Helper()
	cfg := config.Default("main")
	cfg.Changelog.Links = form
	if err := config.Write(dir, cfg); err != nil {
		t.Fatal(err)
	}
	commit(t, dir, "chore: links are "+form)
}

func sameLines(t *testing.T, got, want []string) {
	t.Helper()
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("link lines:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestRelativeLinksNameNoHost(t *testing.T) {
	dir := repo(t, func(c *config.PkConfig) { c.Changelog.Links = config.LinksRelative })
	commit(t, dir, "feat: one")
	release(t, dir, "v0.1.0")
	commit(t, dir, "fix: two")
	release(t, dir, "v0.1.1")
	sameLines(t, linkLines(t, dir), []string{
		"[v0.1.0]: ../../compare/v0.0.0...v0.1.0",
		"[v0.1.1]: ../../compare/v0.1.0...v0.1.1",
	})
}

func TestARelativeFirstReleaseLinksItsCommits(t *testing.T) {
	dir := repo(t, func(c *config.PkConfig) { c.Changelog.Links = config.LinksRelative })
	mustGit(t, dir, "tag", "-d", "v0.0.0")
	mustGit(t, dir, "push", "-q", "--delete", "origin", "v0.0.0")
	commit(t, dir, "feat: first feature")
	release(t, dir, "v0.1.0")
	sameLines(t, linkLines(t, dir), []string{"[v0.1.0]: ../../commits/v0.1.0"})
}

// A release writes every release's link line in the configured form,
// the earlier ones included, in both directions; every other reference
// definition is left as it was.
func TestChangingTheFormRewritesEarlierLinkLines(t *testing.T) {
	dir := repo(t, nil)
	origin := git.RepoURL(dir)
	commit(t, dir, "feat: one")
	release(t, dir, "v0.1.0")
	commit(t, dir, "fix: two")
	release(t, dir, "v0.1.1")

	byHand := []string{
		"[Unreleased]: https://example.com/o/r/compare/v0.1.1...HEAD",
		"[docs]: https://example.com/docs",
		"[v9.9.9]: https://example.com/notes/v9.9.9",
		"[v0.0.5]: https://example.com/o/r/compare/abc1234...v0.0.5",
	}
	writeF(t, dir, "CHANGELOG.md", readCL(t, dir)+strings.Join(byHand, "\n")+"\n")
	mustGit(t, dir, "add", ".")
	mustGit(t, dir, "commit", "-q", "-m", "docs: links by hand")

	setLinks(t, dir, config.LinksRelative)
	commit(t, dir, "feat: three")
	errw := release(t, dir, "v0.2.0")
	want := []string{
		"[v0.1.0]: ../../compare/v0.0.0...v0.1.0",
		"[v0.1.1]: ../../compare/v0.1.0...v0.1.1",
	}
	want = append(append(want, byHand...), "[v0.2.0]: ../../compare/v0.1.1...v0.2.0")
	sameLines(t, linkLines(t, dir), want)
	if !strings.Contains(errw, "Rewrote 2 link line(s) in CHANGELOG.md\n") {
		t.Fatalf("the run must say how many lines it rewrote:\n%s", errw)
	}

	setLinks(t, dir, config.LinksOrigin)
	commit(t, dir, "fix: four")
	errw = release(t, dir, "v0.2.1")
	want = []string{
		"[v0.1.0]: " + origin + "/compare/v0.0.0...v0.1.0",
		"[v0.1.1]: " + origin + "/compare/v0.1.0...v0.1.1",
	}
	want = append(append(want, byHand...),
		"[v0.2.0]: "+origin+"/compare/v0.1.1...v0.2.0",
		"[v0.2.1]: "+origin+"/compare/v0.2.0...v0.2.1")
	sameLines(t, linkLines(t, dir), want)
	if !strings.Contains(errw, "Rewrote 3 link line(s) in CHANGELOG.md\n") {
		t.Fatalf("the run must say how many lines it rewrote:\n%s", errw)
	}
}

// In the origin form the earlier lines follow origin: when it has
// moved, the next release writes them under its new address.
func TestAMovedOriginRewritesEarlierLinkLines(t *testing.T) {
	dir := repo(t, nil)
	was := git.RepoURL(dir)
	commit(t, dir, "feat: one")
	release(t, dir, "v0.1.0")

	bare, err := git.Exec(dir, "remote", "get-url", "origin")
	if err != nil {
		t.Fatal(err)
	}
	moved := filepath.Join(t.TempDir(), "moved.git")
	mustGit(t, dir, "clone", "-q", "--bare", bare, moved)
	mustGit(t, dir, "remote", "set-url", "origin", moved)
	now := git.RepoURL(dir)
	if now == was {
		t.Fatal("setup: origin did not move")
	}

	commit(t, dir, "fix: two")
	release(t, dir, "v0.1.1")
	sameLines(t, linkLines(t, dir), []string{
		"[v0.1.0]: " + now + "/compare/v0.0.0...v0.1.0",
		"[v0.1.1]: " + now + "/compare/v0.1.0...v0.1.1",
	})
}

// With nothing changed, a release adds its section and its line and
// leaves every earlier byte of the file as it was.
func TestAnUnchangedFormLeavesEarlierBytes(t *testing.T) {
	dir := repo(t, nil)
	commit(t, dir, "feat: one")
	release(t, dir, "v0.1.0")
	before := readCL(t, dir)
	earlier := before[strings.Index(before, "## [v0.1.0]"):]

	commit(t, dir, "fix: two")
	errw := release(t, dir, "v0.1.1")
	want := earlier + "[v0.1.1]: " + git.RepoURL(dir) + "/compare/v0.1.0...v0.1.1\n"
	if after := readCL(t, dir); !strings.HasSuffix(after, want) {
		t.Fatalf("the earlier release's bytes changed:\n%s\nwant it to end:\n%s", after, want)
	}
	if strings.Contains(errw, "Rewrote") {
		t.Fatalf("nothing was rewritten, and the run said otherwise:\n%s", errw)
	}
}

// The dry run's stdout is the section and nothing else; the link lines
// the release would rewrite are narration, each before and after.
func TestADryRunListsTheLinkLinesThatWouldChange(t *testing.T) {
	fixedNow(t)
	dir := repo(t, nil)
	origin := git.RepoURL(dir)
	commit(t, dir, "feat: one")
	release(t, dir, "v0.1.0")
	setLinks(t, dir, config.LinksRelative)
	commit(t, dir, "feat: two")
	before := readCL(t, dir)

	code, out, errw := runCL(t, dir, "--dry-run")
	if code != cli.ExitOK {
		t.Fatalf("exit %d: %s", code, errw)
	}
	list := "1 link line(s) in CHANGELOG.md would change:\n" +
		"  - [v0.1.0]: " + origin + "/compare/v0.0.0...v0.1.0\n" +
		"  + [v0.1.0]: ../../compare/v0.0.0...v0.1.0\n"
	if !strings.Contains(errw, list) {
		t.Fatalf("stderr must list the line before and after:\n%s", errw)
	}
	if !strings.HasPrefix(out, "## [v0.2.0] - 2026-09-05") || strings.Contains(out, "v0.1.0") {
		t.Fatalf("stdout must be the section alone:\n%s", out)
	}
	if readCL(t, dir) != before {
		t.Fatal("a dry run changed CHANGELOG.md")
	}
	// The section the dry run printed is the one the release writes.
	release(t, dir, "v0.2.0")
	if !strings.Contains(readCL(t, dir), out) {
		t.Fatalf("the release did not write the dry run's section:\n%s", out)
	}
}

// The rewrite is part of the release commit, so --undo unwinds it.
func TestUndoPutsRewrittenLinkLinesBack(t *testing.T) {
	dir := repo(t, nil)
	commit(t, dir, "feat: one")
	release(t, dir, "v0.1.0")
	before := linkLines(t, dir)
	setLinks(t, dir, config.LinksRelative)
	commit(t, dir, "feat: two")
	if code, _, errw := runCL(t, dir); code != cli.ExitOK {
		t.Fatalf("exit %d: %s", code, errw)
	}
	if got := linkLines(t, dir); got[0] != "[v0.1.0]: ../../compare/v0.0.0...v0.1.0" {
		t.Fatalf("setup: the release did not rewrite the earlier line: %v", got)
	}
	if code, _, errw := runCL(t, dir, "--undo"); code != cli.ExitOK {
		t.Fatalf("undo exit %d: %s", code, errw)
	}
	sameLines(t, linkLines(t, dir), before)
}

func TestAnUnknownLinkFormIsRefused(t *testing.T) {
	dir := repo(t, nil)
	commit(t, dir, "feat: one")
	cfg := config.Default("main")
	cfg.Changelog.Links = "none"
	if err := config.Write(dir, cfg); err != nil {
		t.Fatal(err)
	}
	code, _, errw := runCL(t, dir, "--dry-run")
	if code != cli.ExitState || !strings.Contains(errw, `changelog.links: "none" is not one of [origin relative]`) {
		t.Fatalf("code=%d errw=%q", code, errw)
	}
}

// refLink and parseRefLink are one form: every line the writer makes,
// the reader reads back to the same tags, and a line the writer could
// not have made is not read as one.
func TestLinkLinesReadBackAsWritten(t *testing.T) {
	for _, base := range []string{relativeBase, "https://example.com/o/r"} {
		for _, r := range [][2]string{{"", "v0.1.0"}, {"v0.1.0", "v0.2.0"}, {"v0.9.0", "v1.0.0"}} {
			line := refLink(base, r[0], r[1])
			prev, tag, ok := parseRefLink(line)
			if !ok || prev != r[0] || tag != r[1] {
				t.Errorf("parseRefLink(%q) = %q, %q, %v", line, prev, tag, ok)
			}
		}
	}
	for _, line := range []string{
		"[Unreleased]: https://example.com/o/r/compare/v1.0.0...HEAD",
		"[HEAD]: https://example.com/o/r/compare/v1.0.0...HEAD",
		"[main]: https://example.com/o/r/commits/main",
		"[docs]: https://example.com/docs",
		"[v1.0.0]: https://example.com/notes/v1.0.0",
		"[v1.0.0]:  https://example.com/o/r/commits/v1.0.0",
		"[v1.0.0]: https://example.com/o/r/compare/abc1234...v1.0.0",
		"[v1.0.0]: https://example.com/o/r/compare/v0.9.0...v1.0.1",
		"[v1.0.0]: https://example.com/o/r/commits/v1.0.1",
		`[v1.0.0]: https://example.com/o/r/compare/v0.9.0...v1.0.0 "the title"`,
		"- [v1.0.0]: https://example.com/o/r/commits/v1.0.0",
		"## [v1.0.0] - 2026-01-01",
		"",
	} {
		if _, _, ok := parseRefLink(line); ok {
			t.Errorf("parseRefLink(%q) read a line pk did not write", line)
		}
	}
}

func TestRelinkKeepsEachLinesEnding(t *testing.T) {
	in := "# Changelog\r\n\r\n[v0.1.0]: https://example.com/o/r/commits/v0.1.0\r\n[v0.1.1]: https://example.com/o/r/compare/v0.1.0...v0.1.1"
	want := "# Changelog\r\n\r\n[v0.1.0]: ../../commits/v0.1.0\r\n[v0.1.1]: ../../compare/v0.1.0...v0.1.1"
	got, changed := relink(in, relativeBase)
	if got != want || len(changed) != 2 {
		t.Fatalf("relink = %q (%d changed), want %q", got, len(changed), want)
	}
	if again, changed := relink(got, relativeBase); again != got || len(changed) != 0 {
		t.Fatalf("a second relink changed %d line(s)", len(changed))
	}
}

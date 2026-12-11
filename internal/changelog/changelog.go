// Package changelog implements pk changelog: it generates CHANGELOG.md
// from conventional commits since the last tag and commits the result.
// The commit body carries a Release-Tag trailer so pk release can create
// the git tag at the right moment; pk changelog --undo unwinds a
// release commit that is only on the current branch.
//
// An unconfigured repository is refused, with the hint to run pk init.
// The dry-run section prints on stdout so it can be redirected, with
// all progress on stderr. A refusal exits 2, a bad invocation 1, and a
// failure of pk itself 3.
package changelog

import (
	"errors"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/markwharton/plankit/internal/cli"
	"github.com/markwharton/plankit/internal/config"
	"github.com/markwharton/plankit/internal/git"
	"github.com/markwharton/plankit/internal/hookio"
	"github.com/markwharton/plankit/internal/msg"
	"github.com/markwharton/plankit/internal/version"
)

// now is stubbed in tests to pin section dates.
var now = time.Now

// Cmd is the changelog command.
var Cmd = &cli.Command{
	Name:    "changelog",
	Summary: "Generate CHANGELOG.md from conventional commits and commit it with a Release-Tag trailer",
	Flags: []cli.FlagSpec{
		{Name: "bump", Type: cli.StringFlag, Usage: "Override the inferred bump: major, minor, or patch (the developer's call)"},
		{Name: "dry-run", Type: cli.BoolFlag, Usage: "Print the section to stdout without writing or committing; with --undo, say what would be unwound"},
		{Name: "exclude", Type: cli.StringFlag, Usage: "Comma-separated commit SHAs to drop from the section (the developer's call)"},
		{Name: "undo", Type: cli.BoolFlag, Usage: "Unwind the last pk changelog commit (must be unpushed)"},
	},
	Run: run,
}

// Commit is a parsed conventional commit.
type Commit struct {
	Hash     string
	Type     string
	Scope    string
	Message  string
	Breaking bool
}

// CommitGroup holds commits under one changelog section heading.
type CommitGroup struct {
	Heading string
	Items   []Commit
}

// commitRegex parses conventional subjects: type(scope)!: message
var commitRegex = regexp.MustCompile(`^(\w+)(?:\(([^)]*)\))?(!)?\s*:\s*(.+)$`)

// refLinkDefRegex matches a markdown reference link definition.
var refLinkDefRegex = regexp.MustCompile(`^\[[^\]]+\]:\s`)

const changelogHeader = `# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/),
and this project adheres to [Semantic Versioning](https://semver.org/).
`

func run(ctx *cli.Context) error {
	root, err := cli.Root(ctx.ProjectDir)
	if err != nil {
		return err
	}
	cfg, err := loadConfig(root)
	if err != nil {
		return err
	}
	if ctx.Bool("undo") {
		return undo(ctx, root)
	}
	dryRun := ctx.Bool("dry-run")

	// A dirty tree is a more general failure than the branch checks, so
	// it goes first: fix the tree before worrying about where you are.
	if !dryRun {
		if err := git.CheckCleanTree(root); err != nil {
			return cli.Statef("%v", err)
		}
	}

	branch, err := git.CurrentBranch(root)
	if err != nil {
		return err
	}
	// A dry run writes nothing, so it may read the commits from anywhere.
	if branch == "" && !dryRun {
		return DetachedHead()
	}

	// Guarded branch: the release commit belongs on the working branch.
	for _, protected := range cfg.Guard.Branches {
		if branch != "" && branch == protected {
			err := cli.Statef("you're on %q which is a protected branch; switch to your development branch first", branch)
			if !git.HasOtherLocalBranch(root, branch) {
				err = cli.WithHint(err, "%s", StartBranchHint)
			}
			return err
		}
	}

	// Trunk flow (no release.branch): releases publish from the default
	// branch on origin, so refuse any other branch. Runs before the
	// branch-on-origin check, whose "push it" hint would otherwise walk
	// the user straight into this refusal. Skipped on detached HEAD and
	// when origin advertises no HEAD symref.
	if cfg.Release.Flow() == config.TrunkFlow && branch != "" {
		if _, err := CheckTrunkBranch(root, branch); err != nil {
			return err
		}
	}

	// The branch must exist on origin, or pk changelog succeeds and pk
	// release fails, stranding a Release-Tag commit behind a manual push.
	if branch != "" {
		if err := CheckOnOrigin(root, branch); err != nil {
			return err
		}
	}

	// The latest semver tag anchors the commit range and the next
	// version. No tag anywhere means nothing has been released: the
	// first release covers the whole history from an implied v0.0.0.
	since, err := commitsSinceLastTag(root, branch)
	if err != nil {
		return err
	}
	if since.LatestTag == "" {
		// No local tag: common in a fresh clone that fetched only the
		// working branch, such as a cloud sandbox. Origin's tags decide
		// whether this is a first release, so fetch them and measure
		// again; a dry run reads them instead and fetches nothing. When
		// the fetch fails, the run stops unless origin answers and has no
		// tags.
		if dryRun {
			fromOrigin, found, err := sinceOriginTag(root, branch)
			if err != nil {
				return err
			}
			if found {
				since = fromOrigin
				msg.Sayf(ctx.Stderr, "Read origin's tags without fetching: latest is %s", since.LatestTag)
			}
		} else if _, ferr := git.Exec(root, "fetch", "origin", "--tags", "--quiet"); ferr == nil {
			if since, err = commitsSinceLastTag(root, branch); err != nil {
				return err
			}
			if since.LatestTag != "" {
				msg.Sayf(ctx.Stderr, "Fetched tags from origin: latest is %s", since.LatestTag)
			}
		} else {
			// The fetch failed: only origin saying it has no tags makes this a first release.
			remoteTags, err := lsRemoteTags(root)
			switch {
			case err != nil:
				return OriginUnreachable(err)
			case strings.TrimSpace(remoteTags) != "":
				return cli.WithHint(cli.Statef("no version tags found locally: %v", ferr),
					"origin has tags; fetch them: git fetch --tags")
			}
		}
	}
	latestTag, baseVersion, logRange, commits := since.LatestTag, since.Base, since.Range, since.Commits
	if latestTag == "" {
		total, err := git.CountCommits(root, "HEAD")
		if err != nil {
			return err
		}
		msg.Sayf(ctx.Stderr, "No release yet: the first release covers all %d commits", total)
	}
	if len(commits) == 0 {
		// Say what was measured: the tag the range starts at and how
		// many commits follow it, so "nothing to release", "messages
		// are not conventional", and "the tag is on HEAD" each read as
		// themselves.
		total, err := git.CountCommits(root, logRange)
		if err != nil {
			return err
		}
		after := ""
		if latestTag != "" {
			after = " since " + latestTag
		}
		if total == 0 {
			msg.Sayf(ctx.Stderr, "No commits%s", after)
		} else {
			msg.Sayf(ctx.Stderr, "%d commits%s, none conventional", total, after)
		}
		return nil
	}
	if x := ctx.String("exclude"); x != "" {
		commits = applyExclude(ctx, commits, strings.Split(x, ","))
		if len(commits) == 0 {
			msg.Sayf(ctx.Stderr, "No conventional commits remain after --exclude")
			return nil
		}
	}
	msg.Sayf(ctx.Stderr, "Found %d conventional commit(s)", len(commits))

	bump, err := resolveBump(ctx.String("bump"), commits)
	if err != nil {
		return err
	}
	next := baseVersion.Bump(bump)
	nextTag := next.String()
	// An override is named next to the bump it replaces: the commits
	// decide the version, and a reader of the run sees when they did not.
	if inferred := detectBump(commits); ctx.String("bump") != "" && bump != inferred {
		msg.Sayf(ctx.Stderr, "Generating %s (--bump %s; the commits infer %s)", nextTag, version.BumpName(bump), version.BumpName(inferred))
	} else {
		msg.Sayf(ctx.Stderr, "Generating %s", nextTag)
	}

	// Refuse when HEAD already carries a Release-Tag trailer: one pending
	// release at a time.
	if !dryRun {
		_, pending, err := ReadReleaseTagTrailer(root)
		switch {
		case err == nil:
			return cli.WithHint(
				cli.Statef("changelog for %s is already pending (HEAD has Release-Tag: %s)", pending, pending),
				"to complete the release: pk release; to undo and start over: pk changelog --undo")
		case errors.Is(err, ErrInvalidTrailer):
			// Neither a pending release nor one --undo can remove: pk cannot
			// tell what the commit meant to release, so the person decides.
			return cli.WithHint(
				cli.Statef("%v, so HEAD is not a version pk can release or undo", err),
				"drop or amend that commit by hand, then run pk changelog again")
		}
	}

	groups := groupCommits(commits, cfg.Changelog.Types)
	if len(groups) == 0 {
		msg.Sayf(ctx.Stderr, "No visible commits after grouping (all hidden or unmapped types)")
		return nil
	}
	section := formatSection(nextTag, now().Format("2006-01-02"), groups, cfg.Changelog.ShowScope)

	// Dry run: the section is the artifact, so it goes to stdout and can
	// be redirected; everything else in this command narrates on stderr.
	if dryRun {
		fmt.Fprint(ctx.Stdout, section)
		return previewLinks(ctx, root, cfg)
	}

	// The tree was clean when this run began, so whatever a failed write
	// leaves behind was made by it: pk's stamps, the changelog, and
	// anything a hook edited or created. A refused release puts all of
	// it back and leaves the tree as it found it.
	if err := writeRelease(ctx, root, cfg, latestTag, nextTag, section); err != nil {
		if rerr := git.RestoreTree(root); rerr != nil {
			msg.Warnf(ctx.Stderr, "the tree was not put back: %v", rerr)
			return err
		}
		return cli.WithHint(err, "nothing was committed; the tree is clean")
	}
	msg.Sayf(ctx.Stderr, "Committed %s", nextTag)
	if !ctx.Quiet {
		msg.Hintf(ctx.Stderr, "to tag and push: pk release")
	}
	return nil
}

// writeRelease does everything that touches the tree: it stamps the
// version files, runs the hooks, writes CHANGELOG.md, and makes the
// release commit. Any error it returns leaves the tree for its caller
// to put back.
func writeRelease(ctx *cli.Context, root string, cfg *fullConfig, latestTag, nextTag, section string) error {
	ver := strings.TrimPrefix(nextTag, "v")
	for _, vf := range cfg.Changelog.VersionFiles {
		if err := updateVersionFile(filepath.Join(root, vf.Path), ver); err != nil {
			return cli.Statef("failed to update %s: %v", vf.Path, err)
		}
		msg.Sayf(ctx.Stderr, "Updated %s", vf.Path)
	}
	hookEnv := map[string]string{"VERSION": ver}
	if err := hookio.RunHook(ctx.Stderr, root, "postVersion", cfg.Changelog.Hooks.PostVersion, hookEnv); err != nil {
		return err
	}

	changelogPath := filepath.Join(root, "CHANGELOG.md")
	existing, err := readChangelog(changelogPath)
	if err != nil {
		return err
	}
	updated := insertSection(existing, section)
	// Every link line is written in the configured form, the earlier
	// releases' included, so the file never holds two forms.
	if base := linkBase(root, cfg); base != "" {
		var changed []linkChange
		updated, changed = relink(updated, base)
		if len(changed) > 0 {
			msg.Sayf(ctx.Stderr, "Rewrote %d link line(s) in CHANGELOG.md", len(changed))
		}
		updated = appendRefLink(updated, refLink(base, latestTag, nextTag))
	}
	if err := writeFile(changelogPath, []byte(updated)); err != nil {
		return fmt.Errorf("failed to write CHANGELOG.md: %v", err)
	}

	if err := hookio.RunHook(ctx.Stderr, root, "preCommit", cfg.Changelog.Hooks.PreCommit, hookEnv); err != nil {
		return err
	}

	// Commit. The body carries the Release-Tag trailer pk release reads;
	// no git tag is created here, that is pk release's moment.
	addFiles := []string{"add", changelogPath}
	for _, vf := range cfg.Changelog.VersionFiles {
		addFiles = append(addFiles, filepath.Join(root, vf.Path))
	}
	if _, err := git.Exec(root, addFiles...); err != nil {
		return err
	}
	// Also stage tracked files a hook modified.
	if _, err := git.Exec(root, "add", "-u"); err != nil {
		return err
	}
	if _, err := git.Exec(root, "commit", "-m", "chore: release "+nextTag, "--trailer", "Release-Tag: "+nextTag); err != nil {
		return err
	}
	return nil
}

// undo unwinds a pk changelog commit that nothing else holds: HEAD must
// carry a valid Release-Tag trailer, the tree must be clean, and the
// current branch must be the only branch, tag, or remote-tracking
// branch that contains the commit. That one question refuses a pushed
// commit, a tagged release, and a merge that was not rolled back alike.
// git reset --hard HEAD~1 restores CHANGELOG.md and version files. With
// --dry-run the checks are made and nothing is reset.
func undo(ctx *cli.Context, root string) error {
	// Every reason not to undo is the one refusal, with its reason.
	refuse := func(format string, a ...any) error {
		return cli.Statef("cannot undo: "+format, a...)
	}
	_, trailerValue, err := ReadReleaseTagTrailer(root)
	if err != nil {
		return refuse("%v", err)
	}
	if err := git.CheckCleanTree(root); err != nil {
		return refuse("%v", err)
	}
	holders, err := git.Holders(root, "HEAD")
	if err != nil {
		return err
	}
	// A detached HEAD has no branch of its own, so every holder counts.
	branch, err := git.CurrentBranch(root)
	if err != nil {
		return err
	}
	current := ""
	if branch != "" {
		current = "refs/heads/" + branch
	}
	var others []string
	for _, ref := range holders {
		if ref != current {
			others = append(others, strings.TrimPrefix(ref, "refs/"))
		}
	}
	if len(others) > 0 {
		return refuse("the release commit is also on %s", strings.Join(others, ", "))
	}
	if ctx.Bool("dry-run") {
		msg.Sayf(ctx.Stderr, "Would undo release commit %s; CHANGELOG.md and version files would be restored", trailerValue)
		return nil
	}
	if _, err := git.Exec(root, "reset", "--hard", "HEAD~1"); err != nil {
		return err
	}
	msg.Sayf(ctx.Stderr, "Undid release commit %s; CHANGELOG.md and version files restored", trailerValue)
	return nil
}

// fullConfig is what this command needs from .pk.json: its own section
// with the default type table applied, plus guard and release.
type fullConfig struct {
	Changelog config.ChangelogConfig
	Guard     config.GuardConfig
	Release   config.ReleaseSection
}

func loadConfig(root string) (*fullConfig, error) {
	pk, err := cli.Policy(root)
	if err != nil {
		return nil, err
	}
	pk.Changelog.Types = pk.Changelog.ResolvedTypes()
	return &fullConfig{Changelog: pk.Changelog, Guard: pk.Guard, Release: pk.Release}, nil
}

// parseCommit parses one conventional commit subject and body.
func parseCommit(hash, subject, body string) (Commit, bool) {
	m := commitRegex.FindStringSubmatch(subject)
	if m == nil {
		return Commit{}, false
	}
	c := Commit{Hash: hash, Type: m[1], Scope: m[2], Breaking: m[3] == "!", Message: m[4]}
	if !c.Breaking {
		c.Breaking = BreakingFooter(body)
	}
	return c, true
}

// BreakingSubject reports whether a subject is a conventional one that
// carries the breaking marker: type(scope)!: message. guard asks this
// about a commit before it is made, so it asks about exactly the
// commits this parser will count as breaking.
func BreakingSubject(subject string) bool {
	c, ok := parseCommit("", strings.TrimSpace(subject), "")
	return ok && c.Breaking
}

// BreakingFooter reports whether a commit message carries a BREAKING
// CHANGE or BREAKING-CHANGE footer line.
func BreakingFooter(body string) bool {
	for _, line := range strings.Split(body, "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "BREAKING CHANGE:") || strings.HasPrefix(t, "BREAKING-CHANGE:") {
			return true
		}
	}
	return false
}

// parseLog splits NUL-delimited git log output (%h%x00%s%x00%b%x00).
func parseLog(output string) []Commit {
	if strings.TrimSpace(output) == "" {
		return nil
	}
	fields := strings.Split(output, "\x00")
	var commits []Commit
	for i := 0; i+2 < len(fields); i += 3 {
		hash := strings.TrimSpace(fields[i])
		subject := strings.TrimSpace(fields[i+1])
		body := strings.TrimSpace(fields[i+2])
		if hash == "" || subject == "" {
			continue
		}
		if c, ok := parseCommit(hash, subject, body); ok {
			commits = append(commits, c)
		}
	}
	return commits
}

// sinceTag is what the history says about the next release: the latest
// semver tag (empty before the first release) and its version, the log
// range the release measures, and the conventional commits in it.
type sinceTag struct {
	LatestTag string
	Base      version.Semver
	Range     string
	Commits   []Commit
}

// commitsSinceLastTag reads the range a release measures. A tag outside
// the branch's history is refused here, so every reader measures the
// same thing. Local only: no call reaches origin, because the guard hook
// reads this under its timeout.
func commitsSinceLastTag(root, branch string) (sinceTag, error) {
	latestTag, base, err := LatestTag(root)
	if err != nil {
		return sinceTag{}, err
	}
	outside, err := TagOutsideHistory(root, branch, latestTag)
	if err != nil {
		return sinceTag{}, err
	}
	if outside != "" {
		return sinceTag{}, cli.Statef("%s", outside)
	}
	return measure(root, latestTag, base, latestTag)
}

// lsRemoteTags asks origin for its tags. A variable, as now is, so a test
// can have origin stop answering between the tag fetch and this call.
var lsRemoteTags = func(root string) (string, error) {
	return git.Exec(root, "ls-remote", "--tags", "origin")
}

// measure is the commits since the last release, which is tag at from: the
// tag itself, or the commit origin's tag names when it is not fetched.
func measure(root, tag string, base version.Semver, from string) (sinceTag, error) {
	logRange := "HEAD"
	if from != "" {
		logRange = from + "..HEAD"
	}
	logOutput, err := git.Exec(root, "log", "--format=%h%x00%s%x00%b%x00", logRange, "--reverse")
	if err != nil {
		return sinceTag{}, err
	}
	return sinceTag{LatestTag: tag, Base: base, Range: logRange, Commits: parseLog(logOutput)}, nil
}

// sinceOriginTag measures from origin's last release tag without fetching
// it, for a dry run in a clone with no tags: a dry run writes nothing. The
// commit the tag names must be in the clone, and in the branch's history.
func sinceOriginTag(root, branch string) (sinceTag, bool, error) {
	commits, err := git.RemoteTagCommits(root)
	if err != nil {
		return sinceTag{}, false, OriginUnreachable(err)
	}
	names := make([]string, 0, len(commits))
	for name := range commits {
		names = append(names, name)
	}
	tag, base, ok := version.Latest(names)
	if !ok {
		return sinceTag{}, false, nil
	}
	sha := commits[tag]
	if _, err := git.Exec(root, "cat-file", "-e", sha+"^{commit}"); err != nil {
		return sinceTag{}, false, cli.WithHint(
			cli.Statef("origin's last version tag, %s, names a commit this clone does not have, and a dry run fetches nothing", tag),
			"fetch it, then run the dry run again: git fetch --tags")
	}
	if in, err := git.IsAncestor(root, sha, "HEAD"); err != nil {
		return sinceTag{}, false, err
	} else if !in {
		return sinceTag{}, false, cli.Statef("origin's last version tag, %s, is not in %s's history", tag, branch)
	}
	since, err := measure(root, tag, base, sha)
	return since, true, err
}

// ErrNoCommits reports a range with no conventional commits: nothing to
// infer a bump from.
var ErrNoCommits = errors.New("no conventional commits since the last tag")

// Inference is the bump the commits call for and the commits that call
// for it: every breaking commit for a major, every feat for a minor,
// none for a patch.
type Inference struct {
	Bump    int
	Drivers []Commit
}

// InferBump measures the next release the way pk changelog does: the
// conventional commits since the last tag on the current branch, less
// the excluded hashes. guard reads it to judge a --bump.
func InferBump(root string, excludes []string) (Inference, error) {
	branch, err := git.CurrentBranch(root)
	if err != nil {
		return Inference{}, err
	}
	since, err := commitsSinceLastTag(root, branch)
	if err != nil {
		return Inference{}, err
	}
	commits, _ := excludeCommits(since.Commits, excludes)
	if len(commits) == 0 {
		return Inference{}, ErrNoCommits
	}
	return infer(commits), nil
}

func infer(commits []Commit) Inference {
	bump := detectBump(commits)
	var drivers []Commit
	for _, c := range commits {
		if bump == version.BumpMajor && c.Breaking || bump == version.BumpMinor && c.Type == "feat" {
			drivers = append(drivers, c)
		}
	}
	return Inference{Bump: bump, Drivers: drivers}
}

// Subject renders the commit as its conventional subject,
// type(scope)!: message, for a reader of the log.
func (c Commit) Subject() string {
	var b strings.Builder
	b.WriteString(c.Type)
	if c.Scope != "" {
		b.WriteString("(" + c.Scope + ")")
	}
	if c.Breaking {
		b.WriteString("!")
	}
	b.WriteString(": " + c.Message)
	return b.String()
}

// excludeCommits drops commits whose short hash matches an entry (exact
// match, as the hash appears in CHANGELOG.md parentheses) and returns
// the entries that matched nothing, sorted.
func excludeCommits(commits []Commit, excludes []string) (kept []Commit, unmatched []string) {
	wanted := make(map[string]bool, len(excludes))
	for _, e := range excludes {
		if e = strings.TrimSpace(e); e != "" {
			wanted[e] = false
		}
	}
	if len(wanted) == 0 {
		return commits, nil
	}
	kept = make([]Commit, 0, len(commits))
	for _, c := range commits {
		if _, ok := wanted[c.Hash]; ok {
			wanted[c.Hash] = true
			continue
		}
		kept = append(kept, c)
	}
	for sha, matched := range wanted {
		if !matched {
			unmatched = append(unmatched, sha)
		}
	}
	sort.Strings(unmatched)
	return kept, unmatched
}

// applyExclude is excludeCommits with the unmatched entries warned
// about; they do not fail the run. The filter runs before bump
// detection so the bump reflects the commits that will actually appear.
func applyExclude(ctx *cli.Context, commits []Commit, excludes []string) []Commit {
	kept, unmatched := excludeCommits(commits, excludes)
	for _, sha := range unmatched {
		msg.Warnf(ctx.Stderr, "--exclude %s did not match any commit", sha)
	}
	return kept
}

func detectBump(commits []Commit) int {
	bump := version.BumpPatch
	for _, c := range commits {
		if c.Breaking {
			return version.BumpMajor
		}
		if c.Type == "feat" && bump < version.BumpMinor {
			bump = version.BumpMinor
		}
	}
	return bump
}

func resolveBump(flag string, commits []Commit) (int, error) {
	if flag == "" {
		return detectBump(commits), nil
	}
	level, ok := version.ParseBump(flag)
	if !ok {
		return 0, cli.Usagef("invalid --bump value %q (must be major, minor, or patch)", flag)
	}
	return level, nil
}

// groupCommits groups by section, hidden types excluded, section order
// following the config's first appearance of each section.
func groupCommits(commits []Commit, types []config.TypeConfig) []CommitGroup {
	typeSection := make(map[string]string)
	hidden := make(map[string]bool)
	for _, tc := range types {
		if tc.Hidden {
			hidden[tc.Type] = true
		} else {
			typeSection[tc.Type] = tc.Section
		}
	}
	sectionCommits := make(map[string][]Commit)
	for _, c := range commits {
		if hidden[c.Type] {
			continue
		}
		if section, ok := typeSection[c.Type]; ok {
			sectionCommits[section] = append(sectionCommits[section], c)
		}
	}
	var groups []CommitGroup
	seen := make(map[string]bool)
	for _, tc := range types {
		if tc.Hidden || seen[tc.Section] {
			continue
		}
		seen[tc.Section] = true
		if items, ok := sectionCommits[tc.Section]; ok {
			groups = append(groups, CommitGroup{Heading: tc.Section, Items: items})
		}
	}
	return groups
}

// codeSpanRe matches a balanced single-backtick code span; a lone
// backtick renders literally in GFM, so its surroundings get escaped.
var codeSpanRe = regexp.MustCompile("`[^`]*`")

// charRefRe matches the shapes a character reference can take in GFM
// text: named, decimal (1 to 7 digits), or hexadecimal (1 to 6 digits),
// each ending in a semicolon.
var charRefRe = regexp.MustCompile(`&(#[0-9]{1,7};|#[xX][0-9a-fA-F]{1,6};|[A-Za-z][A-Za-z0-9]*;)`)

// escapeText escapes the two characters where they change meaning in
// GFM text: an & that opens a character reference GFM would decode,
// and every <. A named reference counts only when the name is an HTML5
// entity, decided by the standard library's copy of the same WHATWG
// table GFM uses, so &copy; is escaped and &foo; and a bare & are left
// as written. Everything left alone renders the same escaped or not,
// so the raw CHANGELOG stays readable as text.
func escapeText(s string) string {
	s = charRefRe.ReplaceAllStringFunc(s, func(ref string) string {
		if html.UnescapeString(ref) == ref {
			return ref // not a name GFM knows: literal text already
		}
		return "&amp;" + ref[1:]
	})
	return strings.ReplaceAll(s, "<", "&lt;")
}

// escapeSubject escapes the plain-text parts of a subject, leaving the
// author's backtick code spans verbatim (escaping inside one would
// surface a literal &lt;).
func escapeSubject(s string) string {
	var b strings.Builder
	last := 0
	for _, loc := range codeSpanRe.FindAllStringIndex(s, -1) {
		b.WriteString(escapeText(s[last:loc[0]]))
		b.WriteString(s[loc[0]:loc[1]])
		last = loc[1]
	}
	b.WriteString(escapeText(s[last:]))
	return b.String()
}

func formatSection(ver, date string, groups []CommitGroup, showScope bool) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## [%s] - %s\n", ver, date)
	for _, g := range groups {
		fmt.Fprintf(&b, "\n### %s\n\n", g.Heading)
		for _, c := range g.Items {
			prefix := ""
			if c.Breaking {
				prefix = "**BREAKING:** "
			}
			if showScope && c.Scope != "" {
				prefix += "**" + escapeSubject(c.Scope) + ":** "
			}
			fmt.Fprintf(&b, "- %s%s (%s)\n", prefix, escapeSubject(c.Message), c.Hash)
		}
	}
	return b.String()
}

// insertSection places a new version section above the first existing
// one, or starts a fresh file with the standard header.
func insertSection(existing, section string) string {
	if strings.TrimSpace(existing) == "" {
		return changelogHeader + "\n" + section
	}
	if idx := strings.Index(existing, "\n## ["); idx >= 0 {
		return existing[:idx+1] + section + "\n" + existing[idx+1:]
	}
	if !strings.HasSuffix(existing, "\n") {
		existing += "\n"
	}
	return existing + "\n" + section
}

// readChangelog returns CHANGELOG.md's text, and "" when there is no
// file. Only a missing file starts a new changelog: one that is there
// and cannot be read is never treated as empty and written over.
func readChangelog(path string) (string, error) {
	existing, err := readFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("failed to read CHANGELOG.md: %v", err)
	}
	return string(existing), nil
}

// previewLinks is the dry run's account of the link lines: it says on
// stderr which of the earlier releases' lines the release would
// rewrite, each before and after, and writes nothing. The section on
// stdout stays the whole artifact.
func previewLinks(ctx *cli.Context, root string, cfg *fullConfig) error {
	existing, err := readChangelog(filepath.Join(root, "CHANGELOG.md"))
	if err != nil {
		return err
	}
	base := linkBase(root, cfg)
	if base == "" {
		return nil
	}
	_, changed := relink(existing, base)
	if len(changed) == 0 {
		return nil
	}
	msg.Section(ctx.Stderr, fmt.Sprintf("%d link line(s) in CHANGELOG.md would change", len(changed)))
	for _, c := range changed {
		msg.Itemf(ctx.Stderr, "- %s", c.Old)
		msg.Itemf(ctx.Stderr, "+ %s", c.New)
	}
	return nil
}

// relativeBase is what a link is written under in the relative form.
// GitHub shows CHANGELOG.md at <repository>/blob/<ref>/CHANGELOG.md,
// so two levels up from the file's page is the repository's address,
// on whichever host shows the page.
const relativeBase = "../.."

// linkBase returns what the release links are written under: the
// relative base, or origin's web address. It is "" in the origin form
// when there is no origin, and then no link is written or rewritten.
func linkBase(root string, cfg *fullConfig) string {
	if cfg.Changelog.ResolvedLinks() == config.LinksRelative {
		return relativeBase
	}
	return git.RepoURL(root)
}

// refLink writes a release's link line: the reference definition its
// section heading resolves through.
func refLink(base, prev, tag string) string {
	return "[" + tag + "]: " + LinkTarget(base, prev, tag)
}

// parseRefLink reads a line refLink wrote back into its tags; prev is
// "" for a first release. It reports false for any other line: a
// definition whose label is not a version, whose target is another
// shape or carries a title, or whose target ends at a tag other than
// its label.
func parseRefLink(line string) (prev, tag string, ok bool) {
	label, target, found := strings.Cut(line, "]: ")
	if !found || !strings.HasPrefix(label, "[") || strings.ContainsAny(target, " \t") {
		return "", "", false
	}
	tag = label[1:]
	if _, isVersion := version.ParseSemver(tag); !isVersion {
		return "", "", false
	}
	if strings.HasSuffix(target, "/commits/"+tag) {
		return "", tag, true
	}
	i := strings.LastIndex(target, "/compare/")
	if i < 0 {
		return "", "", false
	}
	prev, end, found := strings.Cut(target[i+len("/compare/"):], "...")
	if _, isVersion := version.ParseSemver(prev); !found || !isVersion || end != tag {
		return "", "", false
	}
	return prev, tag, true
}

// linkChange is one link line a release rewrites.
type linkChange struct{ Old, New string }

// relink writes every release's link line in content under base and
// returns the new text with the lines that changed. A line that is
// not a release's link, and a line already under base, stays byte for
// byte; a rewritten line keeps its own ending.
func relink(content, base string) (string, []linkChange) {
	var changed []linkChange
	lines := strings.SplitAfter(content, "\n")
	for i, line := range lines {
		body := strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
		prev, tag, ok := parseRefLink(body)
		if !ok {
			continue
		}
		if link := refLink(base, prev, tag); link != body {
			changed = append(changed, linkChange{Old: body, New: link})
			lines[i] = link + line[len(body):]
		}
	}
	return strings.Join(lines, ""), changed
}

// LinkTarget returns the address a release's entry links to under
// base: the compare from the previous tag to this one. A compare needs
// two ends, so a first release, which has no previous tag, links its
// tag's commits. Every link to a release is built here.
func LinkTarget(base, prev, tag string) string {
	if prev == "" {
		return base + "/commits/" + tag
	}
	return base + "/compare/" + prev + "..." + tag
}

// appendRefLink appends a reference link definition: single newline when
// following another definition, double when separating from prose.
func appendRefLink(content, refLink string) string {
	if strings.Contains(content, refLink) {
		return content
	}
	s := strings.TrimRight(content, "\n")
	if refLinkDefRegex.MatchString(lastLine(s)) {
		return s + "\n" + refLink + "\n"
	}
	return s + "\n\n" + refLink + "\n"
}

func lastLine(s string) string {
	lines := strings.Split(s, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.TrimSpace(lines[i]) != "" {
			return lines[i]
		}
	}
	return ""
}

// LatestTag returns the clone's latest release tag and its version: the
// highest semver tag, "" before the first release. Every reader of the
// last release asks here, so they all measure from the same tag.
func LatestTag(root string) (string, version.Semver, error) {
	tags, err := git.Tags(root)
	if err != nil {
		return "", version.Semver{}, err
	}
	tag, sv, _ := version.Latest(tags)
	return tag, sv, nil
}

// TagOutsideHistory returns the message for a latest release tag that
// the branch does not contain, or "" when the tag is in the branch's
// history or tag is "". The caller passes the tag it measured from
// LatestTag. A branch rewritten after a release leaves the tag on the
// old commits, and an entry measured from it would list that release's
// work again; the way out is the developer's.
func TagOutsideHistory(root, branch, tag string) (string, error) {
	if tag == "" {
		return "", nil
	}
	in, err := git.IsAncestor(root, tag, "HEAD")
	if err != nil {
		return "", err
	}
	if in {
		return "", nil
	}
	return fmt.Sprintf("the last tag, %s, is not in %s's history: the branch was rewritten after that release, and the next entry would list work %s already released. Move the tag to the commit in the new history that matches the release, or delete it if it was never meant, and update origin's copy of it", tag, branch, tag), nil
}

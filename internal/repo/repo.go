// Package repo holds the repo-model commands: init writes the policy the
// model reads, status reports what the model sees. Together they prove
// internal/config and internal/git.
package repo

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/markwharton/plankit/internal/brief"
	"github.com/markwharton/plankit/internal/changelog"
	"github.com/markwharton/plankit/internal/cli"
	"github.com/markwharton/plankit/internal/config"
	"github.com/markwharton/plankit/internal/git"
	"github.com/markwharton/plankit/internal/msg"
	"github.com/markwharton/plankit/internal/preserve"
	"github.com/markwharton/plankit/internal/version"
)

// InitCmd configures a repository for plankit.
var InitCmd = &cli.Command{
	Name:    "init",
	Summary: "Configure a repository for plankit",
	Flags: []cli.FlagSpec{
		{Name: "branch", Type: cli.StringFlag, Default: "develop", Usage: "Working branch to create when the release branch is the only one"},
		{Name: "dry-run", Type: cli.BoolFlag, Usage: "Preview without making any changes"},
		cli.FormatFlag,
		{Name: "no-commit", Type: cli.BoolFlag, Usage: "Leave .pk.json and .claude/settings.json uncommitted"},
		{Name: "push", Type: cli.BoolFlag, Usage: "Push the release branch, the tag, and the working branch to origin"},
		{Name: "release", Type: cli.StringFlag, Usage: "Release branch to guard (default: the branch currently checked out)"},
	},
	Run: runInit,
}

// configureSubject is the message of the commit init makes.
const configureSubject = "chore: configure plankit"

func runInit(ctx *cli.Context) error {
	root, err := cli.Root(ctx.ProjectDir)
	if err != nil {
		return cli.WithHint(err, "run git init first; plankit configures existing repositories")
	}
	if _, err := os.Stat(config.Path(root)); err == nil {
		// A v0.x repository is configured too, so it lands here when
		// someone re-runs setup out of habit. It has a worse problem
		// than a second .pk.json, so the hint names that one instead.
		hint := fmt.Sprintf("edit %s directly, or run pk status to see the current policy", config.FileName)
		if legacyWiring(root) {
			hint = legacyHint
		}
		return cli.WithHint(cli.Statef("already configured: %s exists", config.FileName), "%s", hint)
	}

	current, err := git.CurrentBranch(root)
	if err != nil {
		return cli.Statef("cannot determine the current branch: %v", err)
	}
	if current == "" {
		return cli.WithHint(cli.Statef("HEAD is detached; pk init configures the branch that is checked out"),
			"check out the branch to guard and release into: git switch <branch>")
	}
	release := ctx.String("release")
	if release == "" {
		// The default is the branch checked out. When the clone recorded
		// another branch as origin's default, that is more likely the
		// release branch, so init refuses to guess and names both.
		release = current
		if def, ok := git.OriginHead(root); ok && def != current {
			return cli.WithHint(cli.Statef("on %s, but origin's default branch is %s", current, def),
				"name the branch to guard and release into: pk init --release %s, or pk init --release %s", def, current)
		}
	}
	working := ctx.String("branch")
	noCommit := ctx.Bool("no-commit")
	push := ctx.Bool("push")
	if working == release {
		return cli.WithHint(cli.Usagef("--branch %q is the release branch; the working branch must be another", working),
			"name the release branch: pk init --release main")
	}
	if push && noCommit {
		return cli.Usagef("--push needs the commit that --no-commit skips")
	}
	if push && !git.HasRemote(root, "origin") {
		return cli.WithHint(cli.Statef("no origin remote to push to"), "add one with git remote add origin <url>, or run without --push")
	}
	pluginVersion, err := brief.PluginVersion(os.Getenv)
	if err != nil {
		return cli.Statef("%v", err)
	}

	// The settings file is the developer's: read it before anything is
	// written, so a file that does not parse refuses the whole run, and
	// refuse to commit one that carries changes init did not make.
	settingsPath := filepath.Join(root, settingsFile)
	_, statErr := os.Stat(settingsPath)
	settingsExists := statErr == nil
	settings, err := readSettings(root)
	if err != nil {
		return err
	}
	missing, differing, err := pluginEntryState(settings)
	if err != nil {
		return cli.WithHint(cli.Statef("%s: %v", settingsFile, err), "fix the file, then run pk init again")
	}
	if settingsExists && len(missing) > 0 {
		clean, err := git.Clean(root, settingsFile)
		if err != nil {
			return cli.Statef("cannot read the state of %s: %v", settingsFile, err)
		}
		if !clean {
			return cli.WithHint(cli.Statef("%s has uncommitted changes", settingsFile), "commit or stash them first: init commits the file with the plugin entries added")
		}
	}
	updatedSettings, err := addPluginEntries(settings, missing)
	if err != nil {
		return cli.Statef("%s: %v", settingsFile, err)
	}
	if !settingsExists {
		updatedSettings = append(updatedSettings, '\n')
	}

	// Each step's condition is judged as if the steps before it ran, so
	// a dry run on an empty repository previews the whole bootstrap.
	hadCommits := git.HasCommits(root)
	willHaveCommit := hadCommits || !noCommit
	// Work committed before init is in the first release with everything
	// after it; init says how much there is and how to keep it as history
	// instead, naming the commit so the command stays exact.
	preceding, last := 0, ""
	if hadCommits {
		tag, _, err := changelog.LatestTag(root)
		if err != nil {
			return cli.Statef("%v", err)
		}
		if tag == "" {
			n, err := git.CountCommits(root, "HEAD")
			if err != nil {
				return cli.Statef("cannot count commits: %v", err)
			}
			sha, err := git.Exec(root, "rev-parse", "--short", "HEAD")
			if err != nil {
				return cli.Statef("cannot read HEAD: %v", err)
			}
			preceding, last = n, sha
		}
	}
	// The working branch is created when the release branch is the only
	// one; the release branch is created, at the root so it carries no
	// unreleased work, when it is named and does not exist.
	branch := ""
	if current == release && willHaveCommit && !git.HasOtherLocalBranch(root, release) {
		branch = working
	}
	createRelease := current != release && willHaveCommit && !git.BranchExists(root, release)

	dryRun := ctx.Bool("dry-run")
	created := []string{}
	do := func(label string, fn func() error) error {
		created = append(created, label)
		if dryRun {
			return nil
		}
		return fn()
	}

	cfg := config.Default(release)
	if err := do(config.FileName, func() error { return config.Write(root, cfg) }); err != nil {
		return err
	}
	files := []string{config.FileName}
	if len(missing) > 0 {
		if err := do(settingsFile, func() error {
			if err := os.MkdirAll(filepath.Dir(settingsPath), 0o755); err != nil {
				return err
			}
			return os.WriteFile(settingsPath, updatedSettings, 0o644)
		}); err != nil {
			return err
		}
		files = append(files, settingsFile)
	}
	// The plans directory is not created here: preserve creates it on
	// first use, so a repository that never preserves a plan never gains
	// the directory.
	if !noCommit {
		if err := do("commit", func() error { return git.CommitPaths(root, configureSubject, files...) }); err != nil {
			return err
		}
	}
	if branch != "" {
		if err := do("branch "+branch, func() error { return git.CreateBranch(root, branch) }); err != nil {
			return err
		}
	}
	if createRelease {
		if err := do("branch "+release, func() error {
			first, err := git.RootCommit(root)
			if err != nil {
				return err
			}
			return git.CreateBranchAt(root, release, first)
		}); err != nil {
			return err
		}
	}
	pushed := []string{}
	if push {
		pushed = append(pushed, release)
		switch {
		case branch != "":
			pushed = append(pushed, branch)
		case current != release:
			pushed = append(pushed, current)
		}
		// A push origin refuses or never answers is the repository's
		// state, with git's own account of it, as in pk release.
		if err := do("push origin "+strings.Join(pushed, " "), func() error { return git.PushRefs(root, pushed...) }); err != nil {
			return cli.Statef("%v", err)
		}
	}

	if ctx.Format == "json" {
		return json.NewEncoder(ctx.Stdout).Encode(map[string]any{
			"root":      root,
			"release":   release,
			"created":   created,
			"committed": !noCommit,
			"branch":    branch,
			"pushed":    pushed,
			"dryRun":    dryRun,
		})
	}
	verb := "created"
	if dryRun {
		verb = "would create"
	}
	msg.Sayf(ctx.Stderr, "plankit configured in %s (%s: %s)", root, verb, strings.Join(created, ", "))
	if ctx.Quiet {
		return nil
	}
	if preceding > 0 {
		msg.Notef(ctx.Stderr, "%d commits precede plankit's and will be in the first release; to keep them as history, tag the last of them: git tag v0.0.0 %s", preceding, last)
	}
	for _, e := range differing {
		msg.Notef(ctx.Stderr, "%s: %s is present with another value; left as it is", settingsFile, e)
	}
	if noCommit {
		hint := fmt.Sprintf("commit %s yourself: guard blocks a session from doing it on %s", strings.Join(files, " and "), release)
		if !hadCommits {
			hint += fmt.Sprintf(", then git switch -c %s", working)
		}
		msg.Hintf(ctx.Stderr, "%s", hint)
	}
	// The session that configured the repository was not briefed at its
	// start, so init hands it the brief here.
	fmt.Fprintf(ctx.Stderr, "\n%s", brief.Text(cfg, pluginVersion))
	return nil
}

// legacyWiring reports the files a v0.x pk setup copied into a
// repository, which the plugin now ships itself. Each path is pk's own
// and cannot be mistaken for a project's, so it marks a repository that
// the same setup also wrote hook entries into.
func legacyWiring(root string) bool {
	for _, p := range []string{
		".claude/install-pk.sh",
		".claude/rules/plankit",
		".claude/skills/pk-configure",
	} {
		if _, err := os.Stat(filepath.Join(root, p)); err == nil {
			return true
		}
	}
	return false
}

// legacyHint names the leftover v0.x files and where the migration steps
// are. The init refusal and the status note both say it.
const legacyHint = "v0.x files are still here; pk help overview says what to remove"

// StatusCmd reports configuration and repository state.
var StatusCmd = &cli.Command{
	Name:    "status",
	Summary: "Report plankit configuration and repository state",
	Flags:   []cli.FlagSpec{cli.FormatFlag},
	Run:     runStatus,
}

// state is the status report; one shape serves text and json.
type state struct {
	Root       string   `json:"root"`
	Configured bool     `json:"configured"`
	Branch     string   `json:"branch,omitempty"`
	Clean      bool     `json:"clean"`
	Preserve   string   `json:"preserve,omitempty"`
	PlansDir   string   `json:"plansDir,omitempty"`
	GuardMode  string   `json:"guardMode,omitempty"`
	GuardPush  string   `json:"guardPush,omitempty"`
	GuardBreak string   `json:"guardBreaking,omitempty"`
	GuardBump  string   `json:"guardBump,omitempty"`
	Guarded    []string `json:"guardedBranches,omitempty"`
	Release    string   `json:"releaseBranch,omitempty"`
	Flow       string   `json:"releaseFlow,omitempty"`
	Plans      int      `json:"plans"`
	Pending    string   `json:"pendingPlan,omitempty"`
	LatestTag  string   `json:"latestTag,omitempty"`
	OriginTag  string   `json:"originLatestTag,omitempty"`
	Unknown    []string `json:"unknownKeys,omitempty"`
}

// originLatestTag is the latest release tag origin advertises, or ""
// when it has none or cannot be asked. A clone that fetched only its
// working branch, as a cloud sandbox does, has no local tags; this is
// how the report says what origin knows without changing the clone.
func originLatestTag(root string) string {
	tag, _, _ := version.Latest(git.RemoteTags(root))
	return tag
}

func runStatus(ctx *cli.Context) error {
	root, err := cli.Root(ctx.ProjectDir)
	if err != nil {
		return err
	}

	s := state{Root: root}
	cfg, err := config.Load(root)
	var missingEntries []pluginEntry
	switch {
	case err == nil:
		s.Configured = true
		s.Preserve = cfg.Preserve.ResolvedMode()
		s.PlansDir = cfg.Preserve.ResolvedDir()
		s.Plans = countPlans(cfg.Preserve.DirPath(root))
		s.GuardMode = cfg.Guard.ResolvedMode()
		s.GuardPush = cfg.Guard.ResolvedPush()
		s.GuardBreak = cfg.Guard.ResolvedBreaking()
		s.GuardBump = cfg.Guard.ResolvedBump()
		s.Guarded = cfg.Guard.Branches
		s.Release = cfg.Release.Branch
		s.Flow = cfg.Release.Flow()
		// The keys the load ignored. Nothing fails on one; the report
		// names them, so a misspelt key is seen.
		if s.Unknown, err = config.UnknownKeys(root); err != nil {
			return cli.Statef("%v", err)
		}
		// The settings file is checked with the policy: a file that does
		// not parse is a problem in every mode, before any report.
		settings, err := readSettings(root)
		if err != nil {
			return err
		}
		if missingEntries, _, err = pluginEntryState(settings); err != nil {
			return cli.Statef("%s: %v", settingsFile, err)
		}
	case err == config.ErrNotConfigured:
		// reported below; carries exit 2 so scripts can probe
	default:
		return cli.Statef("%v", err)
	}

	if branch, err := git.CurrentBranch(root); err == nil {
		s.Branch = branch
	}
	if s.Clean, err = git.Clean(root); err != nil {
		return cli.Statef("%v", err)
	}
	if s.LatestTag, _, err = changelog.LatestTag(root); err != nil {
		return cli.Statef("%v", err)
	}
	if s.LatestTag == "" {
		// A clone with no tags is usually one that fetched only its
		// working branch. Say what origin has, so "none" is never read
		// as "nothing has been released".
		s.OriginTag = originLatestTag(root)
	}
	pending, pendingStale, pendingOK := preserve.PendingPlan(root)
	s.Pending = pending

	if ctx.Format == "json" {
		if err := json.NewEncoder(ctx.Stdout).Encode(s); err != nil {
			return err
		}
		if !s.Configured {
			return silentState()
		}
		return nil
	}

	if !s.Configured {
		fmt.Fprintf(ctx.Stdout, "plankit: not configured in %s\n", root)
		return cli.WithHint(silentState(), "%s", cli.InitHint)
	}

	tree := "clean"
	if !s.Clean {
		tree = "dirty"
	}
	fmt.Fprintf(ctx.Stdout, "plankit status\n")
	line := func(k, v string) { fmt.Fprintf(ctx.Stdout, "  %-10s %s\n", k+":", v) }
	line("project", s.Root)
	branch := s.Branch
	if branch == "" {
		branch = "detached HEAD"
	}
	line("branch", fmt.Sprintf("%s (%s)", branch, tree))
	line("preserve", s.Preserve)
	guarded := "; no protected branches"
	if len(s.Guarded) > 0 {
		guarded = " on " + strings.Join(s.Guarded, ", ")
	}
	line("guard", fmt.Sprintf("%s (push: %s, breaking: %s, bump: %s)%s", s.GuardMode, s.GuardPush, s.GuardBreak, s.GuardBump, guarded))
	line("protect", s.PlansDir+"/ immutable")
	var release string
	switch s.Flow {
	case config.MergeFlow:
		// Name the flow and both branches. The source is the branch
		// checked out, since a release comes from the branch it is run
		// on; standing on the release branch itself leaves it unnamed.
		from := "the working branch"
		if s.Branch != "" && s.Branch != s.Release {
			from = s.Branch
		}
		release = fmt.Sprintf("merge flow: pk ship merges %s into %s and tags it", from, s.Release)
	case config.TrunkFlow:
		// No release branch is a flow, not a gap: say which, and name
		// the branch. The clone's record of origin's default is read
		// first; a clone without one, as a single-branch clone can be,
		// asks origin, the one call pk changelog makes for the same
		// answer. Only a repository with no origin leaves it unnamed.
		release = "trunk flow: pk ship tags origin's default branch"
		def, ok := git.OriginHead(root)
		if !ok {
			def, ok, _ = git.DefaultBranch(root)
		}
		if ok {
			release = fmt.Sprintf("trunk flow: pk ship tags %s, origin's default branch", def)
		}
	}
	line("release", release)
	line("plans", fmt.Sprintf("%d preserved", s.Plans))
	switch {
	case !pendingOK:
		line("pending", "none")
	case pendingStale:
		line("pending", s.Pending+" (missing)")
	default:
		line("pending", s.Pending)
	}
	tag := s.LatestTag
	switch {
	case tag == "" && s.OriginTag != "":
		tag = "none locally; origin has " + s.OriginTag
	case tag == "":
		tag = "none yet"
	}
	line("tag", tag)
	if ctx.Quiet {
		return nil
	}
	if len(s.Unknown) > 0 {
		msg.Notef(ctx.Stderr, "%s: this pk ignores keys it does not know: %s (a newer pk's keys, or misspellings)", config.FileName, strings.Join(s.Unknown, ", "))
	}
	// Readiness: a repository that stopped partway through the bootstrap
	// names its own next step.
	if s.Release != "" && !git.HasOtherLocalBranch(root, s.Release) {
		msg.Notef(ctx.Stderr, "no working branch besides %s; %s", s.Release, changelog.StartBranchHint)
	}
	// The release branch, as git shows it: absent, or in merge flow
	// moved past the last release. The command names the root commit,
	// so it is exact and safe whenever it is run.
	if s.Release != "" && !git.BranchExists(root, s.Release) {
		first, err := git.RootCommit(root)
		if err != nil {
			return cli.Statef("cannot find the root commit: %v", err)
		}
		msg.Notef(ctx.Stderr, "release branch %s does not exist: git branch %s %s creates it at the root, carrying no unreleased work", s.Release, s.Release, first[:min(7, len(first))])
	} else if s.Release != "" && s.LatestTag != "" {
		n, err := git.CountCommits(root, s.LatestTag+".."+s.Release)
		if err != nil {
			return cli.Statef("cannot count commits on %s: %v", s.Release, err)
		}
		if n > 0 {
			msg.Notef(ctx.Stderr, "%s has %d commits not in a release", s.Release, n)
		}
	}
	if s.Branch != "" {
		outside, err := changelog.TagOutsideHistory(root, s.Branch, s.LatestTag)
		if err != nil {
			return cli.Statef("%v", err)
		}
		if outside != "" {
			msg.Notef(ctx.Stderr, "%s", outside)
		}
	}
	// The pending plan names its two ways out, so a pointer left behind
	// by a plan preserved elsewhere is seen and dealt with.
	switch {
	case pendingOK && pendingStale:
		msg.Notef(ctx.Stderr, "the pending plan's file is gone: pk preserve --discard drops the pointer")
	case pendingOK:
		msg.Notef(ctx.Stderr, "a plan is pending: /plankit:preserve commits it, pk preserve --discard drops it")
	}
	if len(missingEntries) > 0 {
		// The entries are rendered by the same code init writes, so the
		// note is the one place a developer sees them spelled out.
		block, err := addPluginEntries([]byte("{}"), missingEntries)
		if err != nil {
			return cli.Statef("%s: %v", settingsFile, err)
		}
		msg.Notef(ctx.Stderr, "%s lacks plugin entries that pk init writes; merge in:\n%s", settingsFile, block)
	}
	// Files a v0.x pk setup copied in mark a repository whose settings
	// may still carry that setup's hook entries, which fire alongside
	// the plugin's.
	if legacyWiring(root) {
		msg.Notef(ctx.Stderr, "%s", legacyHint)
	}
	return nil
}

// silentState is exit-code 2 with no message: status already printed the
// report, the code is the machine-readable part.
func silentState() error { return cli.Silent(cli.ExitState) }

func countPlans(plansDir string) int {
	entries, err := os.ReadDir(plansDir)
	if err != nil {
		return 0
	}
	n := 0
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
			n++
		}
	}
	return n
}

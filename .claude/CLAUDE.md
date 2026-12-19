# CLAUDE.md

IMPORTANT: Follow these rules at all times.

## Critical Rules

- NEVER take shortcuts without asking. STOP, ASK, WAIT for approval.
- NEVER force push. Make a new commit to fix mistakes.
- NEVER commit secrets to version control.
- Only do what was asked. No scope creep.
- When rules conflict, prefer the safer, more reversible action and ask.

## Project Conventions

This file is development context for working on the plankit repository.
It is not plugin content: the plugin ships context through skills/.

### Branch & Workflow

- All changes go through `develop` — never commit directly to `main`.
- Release flow: `pk changelog` (on `develop`) → `pk release` (merges to `main`, pushes, switches back).
- Conventional Commits required. Configured types: `feat`, `fix`, `deprecate`, `revert`, `security`, `refactor`, `perf`, `docs`, `chore`, `test`, `build`, `ci`, `style`, `plan` (hidden).

### Quick Commands

```bash
make build          # docgen + go build -> bin/pk-<os>-<arch>, run as ./bin/pk
make test           # go vet + go test ./... (repo and tools/docgen)
make docs           # compile skills/ into internal/help/data (committed)
make fmt            # gofmt the tree
make dist           # cross-compile all shim targets into bin/
go test -run TestName ./internal/<pkg>   # single test
```

### Language & Build

- **Go, standard library only** in the main module — no third-party
  dependencies. Markdown parsing (goldmark) lives in `tools/docgen`,
  a separate module that runs at build time only.
- Binary: `pk`, single entrypoint at `cmd/pk/main.go`; commands are
  registered in `registry.Commands()` (`internal/registry`).
- Version injected via ldflags; a dev build reports the VCS commit.
- CLI flags use `--kebab-case` (e.g., `--dry-run`, `--project-dir`).

### The plugin is the repository

- `skills/` is the documentation source: one topic per command, plus
  the document pages (the `plankit` overview and `craft`). docgen
  compiles them into IR for `pk help`; the plugin ships the same files
  verbatim. Command pages mirror commands 1:1 and
  `cmd/pk/main_test.go` enforces it.
- `.claude-plugin/` holds plugin.json and marketplace.json (the repo is
  its own marketplace). `hooks/hooks.json` wires brief, guard, protect,
  and preserve through `"${CLAUDE_PLUGIN_ROOT}"/bin/pk`. `bin/` holds the
  committed shims; the per-platform binaries next to them are release
  assets, gitignored.
- `claude plugin validate .` must pass (marketplace run).

### Design

- **All commands resolve to the git repository root** from any
  subdirectory; explicit `--project-dir` paths are taken as given.
- **Safe defaults, opt-in for escalation.** Manual over auto, commit
  over push.
- **Exit taxonomy**: 0 success, 1 usage, 2 state/precondition,
  3 internal. Errors name the fix.
- **Stream discipline**: artifacts on stdout (dry-run sections, JSON
  state), narration on stderr; commit paths keep stdout empty.
- **Presentation is never configured**: flags (`--format`, `--plain`)
  beat env (`NO_COLOR`, `CLICOLOR_FORCE`) beat the TTY probe. Non-TTY
  help output is the exact authored bytes.
- **Hooks never block by failing, and gate on config**: a hook exits 0
  when it acts or declines, reports a problem it cannot act on with
  exit 1, and never exits 2. A repository without `.pk.json` gets a
  fast silent no-op.

### Code Patterns

- Commands are `cli.Command` values with declarative `FlagSpec`s; `Run`
  receives a `cli.Context` (resolved project dir, IO, format). Tests
  drive them through `cli.RunIO` with buffers and real repos in
  `t.TempDir()` (bare origins for push flows). No mocking libraries.
- Package-level `now` variables are stubbed for date-sensitive tests.
- Hook commands read JSON on stdin via `internal/hookio` and never fail
  the tool call on their own errors.

### Configuration

- `.pk.json` is the project config; top-level keys map to commands
  (`guard`, `preserve`, `changelog`, `release`). A value outside a
  key's allowed values fails the file by name; a key the build does
  not know is ignored, so a file written for a newer pk still loads.
- `changelog.versionFiles` stamps JSON version fields (this repo stamps
  `.claude-plugin/plugin.json`). `changelog.hooks` (`postVersion`,
  `preCommit`) and `release.hooks` (`preRelease`, `prePush`) receive
  `$VERSION`; release hooks also get `$TAG`.
- `guard.branches` lists protected branches; `release.branch` selects
  merge flow, empty selects trunk flow.

### Hook Protocol

- **PreToolUse**: permission decisions go on stdout
  (`hookSpecificOutput` with allow/deny/ask), with exit 0.
- **PostToolUse**: `systemMessage` for the user,
  `hookSpecificOutput.additionalContext` for Claude's next turn.
- A hook that fails must not block work: pk hooks report their own
  failures on stderr with exit 1, which Claude Code shows without
  blocking, and never exit 2.

### Commits and Releases

- GitHub Actions are pinned to commit SHAs, not mutable tags.

## Changing pk

Run the test suite at the start of a session and report the status.
Run it before and after each change, so a failure is attributable to
the change.

### Development Standards

- **Preserve the structure you were given.** Let the data model drive
  the code. Never flatten structured data into lists and reconstruct
  it with heuristics; the context is lost at the flattening.
- **Fail fast, no silent fallbacks.** When something required is
  missing or wrong, fail with a message naming it, never a made-up
  default. A documented default for an optional setting is not a
  fallback. The hooks report to stderr the same way with exit 1, which
  Claude Code shows without blocking, and decline to decide; they never
  guess a decision and never exit 2.
- **Grep before done.** When fixing a pattern or renaming, find every
  instance in the repository and change them together. Check: a
  second search shows no hits.
- **Work is done when the checks and a smoke test pass.** Build,
  tests, and lint; then an end-to-end run with specific commands,
  their output, and one case that must fail. A proof whose output you
  did not see is not a proof. A pure internal refactor needs the suite
  only.
- **Diagnostic scripts over rebuild cycles.** Before a second full
  rebuild while debugging, write a minimal script that tests the
  specific issue.
- **A failed text search means not found by this method.** When
  absence drives a change, confirm by parsing the structure (JSON,
  XML, AST), not by matching the text.

### Versions and History

- **The git tag is the single source of truth for the version.** pk
  computes the next version from the latest tag and the commits since
  it, and stamps it into files (`versionFiles`, `pk pin`). Never read a
  version out of a file in code you write; a task that needs the
  release version goes through the changelog config.
- **Don't rewrite history between `pk changelog` and `pk release`.**
  Changelog records commit SHAs; release publishes them.
- **A minor or major release has release notes.** Before shipping one,
  commit `docs/notes/v<version>.md` with `version`, `date`, and `title`
  frontmatter and the notes as prose; `pk changelog --dry-run` gives
  the version. The site renders notes whose tag exists;
  `make site-preview` renders them all for a local look. Patch
  releases get none. Check: this repository's
  `changelog.hooks.postVersion` fails `pk changelog` for a minor or
  major whose note is missing, naming the file, and the tree is left
  clean.
- **Rewrite only unpushed commits.** Confirm the target appears in
  `git log --oneline @{push}..HEAD`. On a branch with no upstream that
  command errors; confirm then that `git branch -r --contains <target>`
  prints nothing. If the target is absent from the first, or the second
  prints a branch, it has been pushed: make a new commit instead.

### This Repository's Shape

- A new surface is a new reader of an existing source, never a new
  copy. The typeahead, the help index, the site's cards, the Flags
  and Settings sections, and the schema all read the frontmatter, the
  flag declarations, and the settings table. If a surface needs its
  own copy of a fact, the design has a leak: fix the source, not the
  copy.
- Follow the recipes in docs/design.md for a new command, policy,
  document, or composed command.
- Facts that live in code are never hand-copied into docs. Generate
  them, or state the concept once in the document that owns it.
- One-liners (a command's `Summary`, a skill's `description`) state
  purpose, not features.
- Say it straight. A heading names what follows ("Sources", "Not
  checked"); a sentence states the fact. No inverted or aphoristic
  constructions: not "Sources, and what is not one", not "Parity is
  not the measure", not "A refused step leaves nothing behind". Before
  finishing a document, a release note, or a commit message, reread
  every heading, every bold claim, and every "X, not Y" sentence and
  rewrite any that a reader has to decode.
- When behavior changes, reread the affected `Summary`, `description`,
  and docs/architecture.md before committing.
- Skills ship verbatim into model contexts: plain markdown, no
  placeholders, no diagrams.
- Names keep their spelling everywhere, including at the start of a
  sentence: `plankit`, `pk`, `craft`, and the command names. A command
  as the subject of a sentence is `pk guard` or "the guard hook",
  never `Guard`.
- Pages name commands in the `pk <name>` form. The `/plankit:` form
  appears where the reader is a session (the brief, a hook message),
  where the thing exists only in Claude Code (craft's prompts), and
  once per document to say what the shortcut form is.
- A summary names the act; the precondition is stated where it is
  checked. Merge flow "merges" on every surface that summarises (the
  status line, the brief, the README, the status and brief pages) and
  "fast-forwards" only where a reader learns why a release refuses
  (the release page, the dry-run preview, the refusal messages,
  docs/architecture.md). The same split holds for any act that can
  refuse: the summary's verb is the act, not the mechanism.
- Derived values (digests, pins, compiled output) are never committed
  to a source branch.

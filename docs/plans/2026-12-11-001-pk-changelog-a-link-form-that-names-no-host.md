# pk changelog: a link form that names no host

## Context

`pk changelog` ends each release by appending one reference definition
to CHANGELOG.md, `[vX]: <origin's web address>/compare/<prev>...vX`, or
`.../commits/vX` for a first release. The address is origin's at the
moment of the release, and earlier lines are never touched.

The links break when the repository is read somewhere else. The case
that raised it: a private repository mirrored to a GitHub Enterprise
Server, where the people who read the changelog work. Every link
points at the private origin, so for them it ends at a login or a 404.
That changelog has 52 link lines and the repository is about to be
archived.

This plan adds a setting, `changelog.links`, with two values:

- `"origin"`, the default: the full address, as today.
- `"relative"`: `../../compare/<prev>...vX` and `../../commits/vX`,
  which name no host.

Every `pk changelog` run that writes a release writes all of pk's link
lines in the configured form, the earlier ones included. There is no
separate rewrite command and no flag, because a setting that only
applied to new lines would leave a file with two forms in it and need
a second act to repair. `--dry-run` lists the lines that will change.

## What is proved, and what is not

Read from public repositories whose changelogs already use
`../../compare/...` reference definitions: the address GitHub's server
writes into the rendered page, and the page it points at.

- Proved on github.com: the file viewed on the default branch, on a
  tag, and on a commit all resolve to `/<owner>/<repo>/compare/...`,
  and the target answers 200.
- Proved on github.com: a branch whose name holds a slash breaks it.
  GitHub counts path segments, so `blob/feature/x/CHANGELOG.md` gives
  `/<owner>/<repo>/blob/compare/...`. No form avoids this; a
  root-anchored `/../../compare/...` breaks the same way.
- Not observed: `../../commits/vX`. It resolves by the same rule.
- Not proved: GitHub Enterprise Server. The proof is the developer
  opening one rewritten link on the mirror, before this merges.
- Not checked: other hosts. They are out of this plan.

A relative link does not resolve where the file is read away from
GitHub's page for it: a local editor's preview, the raw view, and a
site built from the file. plankit.com is such a site
(`tools/docgen/site.go` renders CHANGELOG.md as its own page), so
`origin` stays the default and plankit's own policy file is not
changed.

## Behaviour

- **A release writes every pk link line in the configured form.** The
  new section is inserted, pk's existing lines are rewritten, and the
  new line is appended. All of it is in the release commit, so
  `pk changelog --undo` unwinds it with the release.
- **A pk link line** is a reference definition whose label is a
  version tag and whose target ends `/compare/<prev>...<label>` or
  `/commits/<label>`. Any other line is left byte for byte: a
  definition with another label, a target of another shape, prose.
  A line's own ending is kept.
- **`relative` needs no origin.** `origin` with no origin writes no new
  line and rewrites none, as today it writes none.
- **A change from today, on `origin`:** when origin has moved since
  earlier releases, the next release rewrites the earlier lines to the
  new origin. Today they keep the old address for good. The new
  behaviour is right because the old address is the one that stopped
  working. A repository whose origin has not moved sees no change:
  its lines already match and stay byte for byte.
- **A run that writes no release rewrites nothing.** No commits, or
  none visible, ends the run before the file is read, as now.
- **`--dry-run`** prints the section on stdout exactly as it does now,
  so a redirected dry run is unchanged. The link lines that will change
  are narration, on stderr: a count, then each line before and after.
  The real run says the count in one line; the commit's diff shows the
  lines.

## Inventions

What this adds that pk did not have:

- The setting `changelog.links` and its two values, as constants in
  `internal/config`.
- `ChangelogConfig.ResolvedLinks()`.
- In `internal/changelog`: one exported function that gives a
  release's link address from a base, the previous tag and the tag;
  one that writes the reference definition; one that reads a line back
  into its tag and previous tag; one that rewrites a file's pk lines
  and returns the changes.

Nothing else is new: no command, no flag, no file format, no
dependency.

## Examples to copy

- The `Resolved*` method: `GuardConfig.ResolvedPush` in
  `internal/config/config.go`.
- The settings row: the `guard.push` row in
  `internal/config/settings.go`, with `Values` and `value`, so
  `Validate` refuses any other value and the page and the schema are
  generated from it.
- The tests: `TestSecondReleaseInsertsAboveFirst` in
  `internal/changelog/changelog_test.go`, which drives the command
  through `runCL` against a repository from `repo(t, mutate)` and reads
  the file.

## Seams, and what stops a second copy at each

- **The address of a release's link** is built in one exported
  function in `internal/changelog`. `writeRelease` calls it, and so
  does `tools/docgen/notes.go`, which today has its own copy of the
  `%s/compare/%s...%s` and `%s/commits/%s` formats. docgen already
  imports `internal/changelog`. The notes page keeps origin's full
  address, because it is read on the site; only the copy goes.
- **The line's form** is written by one function and read by one.
  A round-trip test holds them together: every line the writer makes,
  the reader reads back to the same tags.
- **The base** (`../..` or origin's address) is chosen in one function
  from the resolved setting. The append and the rewrite both take it
  from there.
- **The changes** are computed by one function over the file's text.
  The dry run prints what it returns; the real run writes what it
  returns.
- **The setting's values** are the constants. The settings row,
  `ResolvedLinks` and the changelog code all use them.
- **The Settings block and the schema** are generated from the
  settings row by `make docs` and the site build. Neither is edited by
  hand.

## Files

- `internal/config/config.go`: the constants, the `Links` field in
  `ChangelogConfig` in key order (after `Hooks`), `ResolvedLinks`.
  `Default()` does not state it, as it does not state `showScope`: an
  absent key means `origin`, and a new policy file stays as short as
  it is.
- `internal/config/settings.go`: the row.
- `internal/changelog/changelog.go`: the four functions; `writeRelease`
  rewrites then appends; the dry run reads the file and lists the
  changes. `appendRefLink` stays as the one place a line is appended.
- `tools/docgen/notes.go`: calls the shared address function.
- `skills/changelog/SKILL.md`: a short section, "Links", in plain
  prose: what each form writes, that every release brings pk's lines
  to the configured form, where a relative link resolves, and where it
  does not (a branch with a slash in its name, a local preview, the
  raw view, a site built from the file). The sentence on GitHub
  Enterprise Server is written from the result of the developer's
  click. Then `make docs`.
- Reread, and change only if a sentence is no longer true: the
  command's `Summary`, the page's `description`,
  `docs/architecture.md`, `docs/design.md` "How a release is
  computed", and the comment on `notesHTML`.

## Tests

`make test` before and after each step. Each new test is seen to fail
on its break before it is kept. All run the command against real
repositories.

- `relative`, later release: the line is
  `[v0.1.1]: ../../compare/v0.1.0...v0.1.1`.
- `relative`, first release: the line is `[vX]: ../../commits/vX`.
- The switch: two releases on `origin`, the setting changed to
  `relative`, a third release. All three lines are relative. A
  hand-written `[Unreleased]: https://...` line, a definition with a
  non-version label, and a version label whose target is another shape
  are byte for byte as they were. stderr gives the count.
- Origin moved: releases against one origin, origin's URL changed, the
  next release. The earlier lines name the new origin.
- Nothing moved: with the setting absent, a second release leaves
  every earlier byte of the file as it was.
- The dry run: stdout is exactly the section, stderr lists each
  changing line, and the file is unchanged.
- `--undo` after a rewriting release: the earlier lines are back in
  their old form.
- The case that must fail: `"links": "none"` in `.pk.json` is refused
  at load with exit 2, naming the key and the two values.
- The round trip of writer and reader, both shapes and both bases, and
  lines that are not pk's read as not pk's.
- A file with CRLF endings keeps them on rewritten lines.

## Commits

On a new branch, `feat/changelog-links`, from `develop`. None is
pushed.

1. `refactor(changelog): one function gives a release's link address`,
   with `notes.go` calling it. No behaviour changes; the suite holds
   it.
2. `feat(changelog): changelog.links selects the form of the links`:
   the setting, the rewrite, the tests, the page, and the regenerated
   docs.

## Proof before merge

By the session, with the development build in a scratch repository
whose origin is a local bare clone: three releases on `origin`; the
setting changed; `pk changelog --dry-run` with its two streams shown;
`pk changelog`, with the file's link lines before and after; and the
case that must fail, exit code shown.

By the developer, on the repository with the 52 lines, with the
development build: the dry run lists 52 lines; the run rewrites them;
one link is opened on the mirror. Two facts for that run:

- The released pk does not know `changelog.links`. While that
  repository's `.pk.json` carries the key, the installed hooks report
  it as an unknown key and take no action, guard included, until a
  release with this change is installed.
- `pk changelog --undo` unwinds the release commit if the run was only
  for the proof.

The branch merges to `develop` after the click, and that is the
developer's decision.

## Not in this plan

- A `none` form. Section headings are written `## [vX]`, so with no
  link lines they would show their brackets, and no case needs it.
- A rewrite outside a release.
- Hosts other than GitHub, and a branch with a slash in its name,
  which no form survives.
- The site's link form: plankit.com keeps full addresses.
- plankit's own `.pk.json`: unchanged.
- The release note. This is a `feat`, so the release that carries it
  is a minor and needs `docs/notes/<version>.md`; it is written when
  the developer decides to release.
- Merging, pushing, releasing, and `pk preserve`: the developer's.

## Verification

- `make test` passes before and after each commit; `go test -race
  ./...` passes; `make docs` leaves no diff after the second commit;
  `gofmt -l .` prints nothing.
- Each new test seen to fail on its break, with the output.
- The scratch-repository run above, with commands and output.
- A second search shows one place that builds a compare address:
  `grep -rn 'compare/' --include='*.go' internal tools cmd`, outside
  tests.

## The report

Once, at the end: the two commits; each test with the break it failed
on; the scratch run's commands and output; the reread pages and what
changed in each; and what is left for the developer, which is the run
on the 52 lines, the click, the Enterprise Server sentence that
follows from it, the merge, and the release note.

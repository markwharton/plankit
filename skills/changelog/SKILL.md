---
name: changelog
description: Generate CHANGELOG.md from conventional commits and stage a release with the Release-Tag trailer
---

# pk changelog

Reads the conventional commits since the last version tag, infers the
next version, writes the section into `CHANGELOG.md`, and commits with
a `Release-Tag` trailer. It leaves the release untagged; `pk release`
tags it, so the release stays a two-step: generate and review, then
tag and push.

## Version inference

The last version tag is the highest tag that names a release. A
pre-release tag, such as `v1.2.0-rc.1`, is not one, and is passed over.

A breaking change (`type!:` or a `BREAKING CHANGE:` footer) bumps
major, `feat` bumps minor, anything else bumps patch. The commits
decide the version; `--dry-run` shows the one they infer, and a version
named before the commits existed is a guess, never a target. When the
inferred version is not the one expected, stop and say so. A commit
with the wrong type is fixed by amending its type, while it is
unpushed, not by overriding the bump.

`--bump major|minor|patch` overrides the inference, and the run names
the override next to the version it generates:

```
Generating v0.8.1 (--bump patch; the commits infer minor)
```

`--bump` and `--exclude` are the developer's: `--bump` for the case
the commits cannot show, `--exclude` to leave commits out of the
section. Use either only when the developer asks, with the exact value
given. guard asks before a `--bump` lower than the commits infer; see
`pk help guard`, Version bumps.

Types map to sections via `changelog.types` in `.pk.json`; hidden
types are tracked but never listed. The default table `pk init`
writes:

```
feat       Added
fix        Fixed
deprecate  Deprecated
revert     Removed
security   Security
refactor   Changed
perf       Changed
docs       Documentation
chore      Maintenance
test       Maintenance
build      Maintenance
ci         Maintenance
style      Maintenance
plan       (hidden: written by pk preserve, never listed)
```

Edit `changelog.types` to rename sections, add types, or hide more.
An empty table means the default table.

## Usage

```bash
pk changelog --dry-run
pk changelog
pk changelog --exclude abc1234,def5678
pk changelog --undo
```

`--dry-run` prints the section to stdout and runs on a dirty tree.
`--exclude` drops commits by short hash before bump inference.
`--undo` unwinds the release commit, restoring `CHANGELOG.md` and
version files. It refuses unless the tree is clean and the commit is
only on the current branch: not pushed, not tagged, not merged. With
`--dry-run` it makes the same checks, says what it would unwind, and
changes nothing.

`changelog.versionFiles` names JSON files whose root `version` field
is spliced in place, formatting preserved. `postVersion` and
`preCommit` hooks run with `$VERSION` (no v prefix). When a version
file or a hook fails, nothing is committed and the tree goes back to
how the run found it, a hook's own changes included.

Run it from the working branch. A protected branch is refused, and so
is a detached HEAD, except by `--dry-run`. The
last version tag must be in the branch's history: a branch rewritten
after a release is refused, naming the tag, because the entry measured
from it would list that release's work again. Move the tag to the
matching commit in the new history, or delete it if it was never
meant, and update origin's copy.

## The first release

No version tag means nothing has been released. The first release
covers the whole history from an implied `v0.0.0`, and its entry links
to the tag's commits rather than a compare. The run says so first:
`No release yet: the first release covers all N commits`. To keep
earlier history out of it, tag `v0.0.0` at the last commit that is
history before running `pk changelog`; everything after that tag is
the first release.

A clone with no local tags is not a first release when origin has
them: a fresh clone that fetched only the working branch, as a cloud
sandbox does. `pk changelog` fetches origin's tags first and says so,
`Fetched tags from origin: latest is v1.2.0`, then measures from that
tag. Only when the fetch itself fails does it stop, with the error and
the hint `git fetch --tags`. `--dry-run` fetches nothing: it reads
origin's tags and says so, `Read origin's tags without fetching: latest
is v1.2.0`, and when that tag is on a commit the clone does not have,
it stops and gives the same hint.

## Links

Each release's heading links to what the release changed: the compare
from the previous tag to its own, or its tag's commits for a first
release. `pk changelog` keeps one link line per release at the end of
`CHANGELOG.md`, in the form `changelog.links` names:

```
origin    [v1.2.0]: https://github.com/acme/widgets/compare/v1.1.0...v1.2.0
relative  [v1.2.0]: ../../compare/v1.1.0...v1.2.0
```

`origin`, the default, writes origin's web address. The link works
wherever the file is read, for as long as the repository is at that
address. `relative` names no host: the link is resolved by the page
that shows the file, so it follows the repository to a new host or to
a mirror.

A run that writes a release writes every release's link line in the
configured form, the earlier releases' included. After `changelog.links`
changes, or after origin moves in the `origin` form, the next release
rewrites the earlier lines; `--dry-run` lists each of them on stderr,
before and after, and the run says how many it rewrote. A line that is
not a release's link is left as it is: a reference definition whose
label is not a version, or whose target is not a compare or commits
address ending at that version.

A relative link works on GitHub's page for the file, on the default
branch, a tag, or a commit. It does not work on a branch whose name
contains a slash, in a local preview of the file, in the raw view, or
on a site built from the file.

## Flags

<!-- generated: flags -->
```
  --bump <value>
        Override the inferred bump: major, minor, or patch (the developer's call)
  --dry-run
        Print the section to stdout without writing or committing; with --undo, say what would be unwound
  --exclude <value>
        Comma-separated commit SHAs to drop from the section (the developer's call)
  --undo
        Unwind the last pk changelog commit (must be unpushed)
```

Every command also accepts `--plain`, `--project-dir <value>`, and `--quiet`; see `pk help help`.
<!-- /generated: flags -->

## Settings

<!-- generated: settings -->
The `changelog` section of `.pk.json`:

```
"changelog": {
  "hooks": {
    "postVersion": "<command>",
    "preCommit": "<command>"
  },
  "links": "origin" | "relative",
  "showScope": true | false,
  "types": [{ "hidden": true | false, "section": "<section>", "type": "<type>" }, ...],
  "versionFiles": [{ "path": "<path>", "type": "json" }, ...]
}
```

- `changelog.hooks.postVersion`: a shell command; default none. Runs after the version files are stamped and before CHANGELOG.md is written, with `$VERSION`.
- `changelog.hooks.preCommit`: a shell command; default none. Runs before the release commit, with `$VERSION`.
- `changelog.links`: `origin` or `relative`; default `origin`. Each release's link in CHANGELOG.md is written under origin's web address, or as a path relative to the file, which names no host.
- `changelog.showScope`: `true` or `false`; default `false`. Includes each commit's scope in its changelog entry.
- `changelog.types`: a list of `{"type", "section", "hidden"}` rows; default the table under `pk help changelog`. Maps commit types to changelog sections; a hidden type is tracked and never listed; an empty list means the default table.
- `changelog.versionFiles`: a list of `{"path", "type"}` rows; default none. JSON files whose root `version` field is stamped in place at release.

A value outside these fails the whole file when it loads, with a message naming the key: `pk` commands exit 2, and each hook reports the message and takes no action until it is fixed. An absent key means its default. A key this version of pk does not know is ignored, so a file that sets a newer version's key still loads; `pk status` names each one, so a misspelt key is seen. `pk status` also reads the file back and reports the first problem.
<!-- /generated: settings -->

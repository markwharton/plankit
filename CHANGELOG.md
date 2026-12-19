# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/),
and this project adheres to [Semantic Versioning](https://semver.org/).

## [v1.11.1] - 2026-12-20

### Fixed

- the --push help no longer names a tag (4076777)

### Documentation

- the page no longer points at pk's source (98e6905)

### Maintenance

- CLAUDE.md matches the code on the registry, the notes path, and craft (83f6304)
- CLAUDE.md states the critical rules without capitals (74883c1)

## [v1.11.0] - 2026-12-11

### Added

- changelog.links selects the form of the links (8ff4468)
- pk status names the keys it does not know (ee09f76)

### Fixed

- a key pk does not know is ignored (78006a3)

### Changed

- one function gives a release's link address (672725c)

### Documentation

- release notes for v1.11.0 (88cfb21)

### Maintenance

- validate the plugin without --strict (b7d7519)

## [v1.10.5] - 2026-12-04

### Documentation

- one session writes the code (62dc3bc)

## [v1.10.4] - 2026-11-28

### Fixed

- rehearse a dry run when the release branch is only on origin (75873fb)
- make --undo with --dry-run change nothing (8da1795)
- run preRelease on the working branch, before the merge (0496aec)
- pass over a pre-release tag when finding the last release (02571be)
- refuse a Release-Tag trailer that is not a version (a1818e1)
- a dry run reads origin's tags and fetches nothing (6c15df7)
- refuse when the tag fetch fails and origin does not answer (73cdeaa)
- a dry run reads origin's branches and fetches nothing (e15ac39)

### Documentation

- name what a failed ship undoes, and what stays (a472538)
- say the release is left untagged (93d4e55)

## [v1.10.3] - 2026-11-22

### Fixed

- read here-document commit messages for the breaking check (39b9f3c)
- read a here-document's body as data, not commands (b91e45c)

### Documentation

- build an approved plan through and report once (c307dcc)
- check for unpushed commits on a branch with no upstream (b31b172)

## [v1.10.2] - 2026-11-20

### Fixed

- report files left by a v0.x pk setup (76482a7)

### Documentation

- agents do not know what the others are writing (1b0cfce)

## [v1.10.1] - 2026-11-18

### Documentation

- craft has standards for working with agents (5180b98)

### Maintenance

- pin Go toolchain to 1.27.3 (03bfd0f)

## [v1.10.0] - 2026-11-09

### Added

- turn on plugin auto-update in .claude/settings.json (6f5ddce)

### Fixed

- report an approved plan whose path is outside the plans directory (38bbadc)

### Documentation

- say which pk the hooks run and how a project-scope install is updated (de8d4b6)
- release notes for v1.10.0 (cb8e344)

### Maintenance

- bump github.com/yuin/goldmark in /tools/docgen (169ca42)

## [v1.9.0] - 2026-11-07

### Added

- pk guard counts am, cherry-pick, pull, and revert as mutations (6f46e93)

### Fixed

- the latest release tag is the highest semver tag for every reader (5b2723e)
- a refused release puts the whole tree back, hook changes included (215813b)
- a plan whose commit failed is committed on the next run (8d8abfd)
- a lifecycle hook command keeps the ${NAME} forms that are not pk's (e13ff33)
- pk guard reads git through quotes, background commands, subshells, and shell keywords (979cec6)
- pk brief states the push policy and the release flow whatever guard.mode is (db3c0d9)
- a detached HEAD is refused by name, in changelog and release (05b3157)
- pk pin reports a file it cannot read, where it called it missing (7c4ba98)
- pk protect recognises the plans directory by its identity on disk (c3c74ea)
- a failed preserve is reported, and a typed run exits non-zero (f10cfe9)
- a payload that does not parse is reported with exit 1 by every hook (7a89006)
- a plan path that climbs out of the plans directory is refused (221cc12)
- an unreachable origin is a precondition, exit 2 with a hint (3a94667)
- pk status and pk init treat a detached HEAD as no branch (0c5b325)
- a version file's type and the release branch's name are checked at load (7d96e77)
- read failures that were dropped are reported (a7feb3e)
- an & is escaped only where GFM would read a character reference (20fd001)

### Security

- a credential in origin's URL never reaches CHANGELOG.md (810bf99)
- wrangler and mermaid run at exact versions (fbfe82a)
- the deploy and tap tokens reach only the step that uses them (438537c)

### Changed

- a refusal or a git failure raised by more than one command is worded once (ccdfc86)
- lifecycle hooks, hook reports, and the breaking marker each have one implementation (82fc9ce)
- pk pin walks its target once, and the undo refusal is written once (7f2698f)
- docgen reads the IR, versions, tags, and frontmatter from the main module (9ea3808)
- mode values, the help style table, and list joining each have one definition (90dfa12)
- narration reads in one style, a capital at the start and no full stop (b3420c5)
- every permission reason opens with the hook's name (9b9f4c1)

### Documentation

- say it straight, no inverted or aphoristic phrasing (cbeacf5)
- a claim names the thing and what it does; work from the facts, then reread (0a9ecdf)
- release notes for v1.9.0 (97d21f6)

### Maintenance

- make test runs the docgen tests (f374d6c)
- Dependabot watches the docgen module (a9b56f3)
- stale comments, an unused target name, and a doubled hook entry are cleared (509d1b5)
- the stylesheet's sizes, radii, and fonts are tokens, and the repository address is written once (0255883)
- one local build, the platform binary behind the bin/pk shim (6e93b49)
- the download redirects are derived from the Makefile's platform list (e7f46bb)

## [v1.8.3] - 2026-11-06

### Fixed

- plans live under CLAUDE_CONFIG_DIR when it is set (7254bec)
- pk changelog --undo refuses a release commit that something else holds (1112c81)
- a failed release undoes the changelog commit ship made (8106e4a)

### Documentation

- the opening and plugin description say what plankit is (4d7bfb8)

## [v1.8.2] - 2026-11-03

### Fixed

- add the skip-ci marker only when the plan is the only unpushed work (b461dc7)

## [v1.8.1] - 2026-11-01

### Changed

- one Flow method names the release flow for every command (b891fb4)

### Documentation

- the merge-flow line on the release branch (e7c48e7)
- a summary names the act, the precondition is stated where it is checked (dd4c291)

### Maintenance

- the site builds unstamped when no tag exists (4486611)
- the Makefile names both workflows that pass VERSION (fd16dc0)

## [v1.8.0] - 2026-11-01

### Added

- the release line names the merge flow and its branches (d0236f9)

### Documentation

- pk release says when each flow fits and how to move between them (41c61bc)
- release notes for v1.8.0 (3d2f1aa)

### Maintenance

- stamp the site's pk with the latest release so the demo brief names it (3ee5b55)

## [v1.7.2] - 2026-10-30

### Fixed

- pk status reports origin's latest tag when the clone has none (ad461b9)
- pk status names the trunk flow instead of an empty release line (3b03780)
- pk status says "no protected branches" instead of a dangling "on" (f27a3d7)

## [v1.7.1] - 2026-10-30

### Fixed

- the trunk-flow hint no longer prescribes a local merge (9253fa1)
- pk changelog fetches origin's tags when the clone has none (c94dfd4)

### Documentation

- overview explains how cloud sessions get the plugin (69a7ef1)

### Maintenance

- state guard.bump in .pk.json (1b6bb6e)

## [v1.7.0] - 2026-10-19

### Added

- ask before a --bump lower than the commits infer (645bb09)
- --discard removes the pending plan pointer (a7b5c35)
- report the pending plan (eaa9797)

### Documentation

- the commits decide the version (ec50f94)
- release notes for v1.7.0 (a1f44a5)

## [v1.6.3] - 2026-10-08

### Fixed

- pk preserve commits only the plan file (049fc4d)

## [v1.6.2] - 2026-10-06

### Maintenance

- display name is plankit, lowercase (61a6f3e)

## [v1.6.1] - 2026-10-05

### Fixed

- the last version tag must be in the branch's history (26e350c)

## [v1.6.0] - 2026-10-05

### Added

- no tag means nothing has been released (69c5d11)
- no baseline tag, and the release branch is created at the root when named (802ad45)
- note a missing release branch and one ahead of its tag (6354c81)

### Fixed

- name the tag the range starts at and how many commits follow it (ee6af28)

## [v1.5.1] - 2026-10-04

### Documentation

- the release push is the one thing that leaves the machine (8452812)
- privacy page on the site, linked from the manifest (9d72469)

### Maintenance

- documentation and support URLs in the manifest (3fdb135)

## [v1.5.0] - 2026-10-04

### Added

- the shim falls back to pk on PATH and the brief says when it is behind (a0b31ae)

### Fixed

- source builds report dev plus the commit on Go 1.24 (96922e3)

### Documentation

- say what the plugin runs (43add67)

### Maintenance

- move CLAUDE.md under .claude, outside the plugin root (82ea840)
- listing icon and homepage, with room under the mark (f52e88f)
- commit the plugin tree to the plugin branch (3da2010)

## [v1.4.0] - 2026-10-03

### Added

- carry the plugin entries in .claude/settings.json (177effa)

### Fixed

- refuse to guard a working branch when origin's default is another (b018265)

### Changed

- move the version splice onto internal/jsonsplice (e4faf33)

## [v1.3.0] - 2026-09-26

### Added

- --plan names the plan to preserve, for a plan revised after approval (f3e7d53)
- preserve.dir names the plans directory, docs/plans by default (2dba495)

### Documentation

- how the pointer is set and where it lives (3e23d70)
- pages say the plans directory (6433bd0)
- release notes for v1.3.0 (4b83d19)

## [v1.2.1] - 2026-09-23

### Fixed

- pk release treats a local-only release branch as a first release (7b5af99)
- site fits small screens and keeps the topic list in view (490618f)

### Maintenance

- make site-serve previews the site, on a phone too (f457973)

## [v1.2.0] - 2026-09-20

### Added

- pk init carries the bootstrap through: commit, tag, branch, brief (8b56356)

### Fixed

- pk init names v0.x wiring when it refuses (d0f1d2e)

### Documentation

- release notes for v1.2.0 (e8c5485)

## [v1.1.0] - 2026-09-12

### Added

- the brief names the plugin's version (1d596e7)
- pk help document, and man pages from the same source (d444cd9)

### Fixed

- a shipped release is not a pending one (4853df1)
- a typed pk preserve with nothing pending says so (9ad12df)

### Documentation

- how to update the plugin (a6961bd)
- the ship page says when a release starts (8ba5f07)
- release notes for v1.1.0 (8067d3b)
- how a release note is written (94d454d)
- the v1.0.0 note takes the bold lead-ins (06cf367)
- pk help document in the note and the help page (1db43d0)
- the help page says what you get (d466c18)
- which shell runs a release hook (17e6777)

## [v1.0.2] - 2026-09-06

### Maintenance

- the site deploys once per release; the tap dispatch reports its status (1869fab)
- the old site's /pk and /pk/notes paths redirect to their new homes (9ab36b0)

## [v1.0.1] - 2026-09-06

### Fixed

- release binaries carry the tag's version; the tap gets checksums and its dispatch (6b2df44)

## [v1.0.0] - 2026-09-06

### Added

- layer 0 — execution frame (332aed5)
- layer 1 — help engine (IR, docgen, renderer, pk help) (223104d)
- layer 2 — repo model (config, git, init, status) (2a28e10)
- layer 3 — hook trio (hookio, guard, protect, preserve) (b86df26)
- layer 4 — release machinery (changelog, release, pin) (8e11630)
- layer 5 — plugin shell (005409c)
- layer 6 — supply chain and migration (5cfda65)
- guard asks before a breaking marker; pk ship; conventions taught at init; the built system documented (3fdb457)
- plankit.com generated from the repository; the marketplace pin published with the release, never committed (32555e8)
- craft; pk brief; the documents split by audience; the rules for changing pk (979157e)
- flags and settings generated into every page; the policy file's JSON Schema (b8da46a)
- the site carries the pk icon (5b0385b)

### Fixed

- protect resolves symlinks through the nearest existing ancestor (eb20f5a)
- stray arguments refused frame-wide; go-install version; documentation pinned to the code it describes (3f72d8f)
- hooks report a broken policy file; --format where honored; a flag after a positional; release notes checked before the release (7b21f25)

### Documentation

- every document says the fact; the front page runs pk (479ff3f)
- release notes for v1.0.0 (1b91ab5)

### Maintenance

- **BREAKING:** clear the ground for the plugin-first rewrite (cf91c99)
- cover config load and validation directly (085394a)

## [v0.30.0] - 2026-08-24

### Added

- trunk flow releases only from the default branch on origin (dff6439)

## [v0.29.3] - 2026-08-23

### Fixed

- correct pk release step order and pk changelog tag claim in usage text (9c05e7e)
- align pk setup, status, and rules usage lines with the README command table (5eb12f6)

### Changed

- read .pk.json once per run (3efb54e)

### Documentation

- say-the-fact prose standard, and the docs rewrite prompt (b6079d8)
- correct fifteen behavior claims against the source (251193b)
- state the fact in place of idiom, referents, and personification (c218b16)
- clarity pass over the rule bullets (37badb2)
- smooth two echoes the style pass introduced (e4c2574)
- ground the Claude's Cycles citations; document the dry-run divergence message (c395b4f)
- reinstate discipline-is-the-multiplier, with its definition attached (8acd0fc)

### Maintenance

- retarget workshop-notes to the rebuilt site and add a field-note mode (123d165)
- cover the shaped-path failures and a malformed ruleset template (c632fc5)
- make cover shows per-function coverage for the release diff (bc56f01)

## [v0.29.2] - 2026-08-16

### Fixed

- pin the branch-protection ruleset to the release branch by name, not ~DEFAULT_BRANCH (d151bd5)
- never commit on the release branch once the working branch exists (22d0dd1)
- name the flow on the ready line (5b776a4)

### Documentation

- merge flow to trunk flow, and why the config change lands last (4486e61)

## [v0.29.1] - 2026-08-14

### Security

- bump go toolchain to 1.26.6 (fdceff6)

## [v0.29.0] - 2026-08-13

### Added

- replace /conventions with /pk-configure (9331bf5)
- accept a bare colon so --name pins YAML and frontmatter (6cc8829)

### Fixed

- exit 0 with a warning when a pin target has no match (68cc619)

### Documentation

- lead adoption with plain main; develop-to-main is the opt-in layer (ea6baa1)
- add single-test command, evals harness, and maintainer skills to CLAUDE.md (3e5e545)
- add Simplified Technical English to resources (6e27ea0)
- cap reference-doc sentences at 25 words (ace5391)
- split over-length sentences in reference docs (8ecd298)
- compare all four lifecycle hooks in one place (2f257c9)

### Maintenance

- gate on pk rules --lint --strict (5215787)
- align workshop-notes emitted voice rules with the authoritative section (caeca78)

## [v0.28.1] - 2026-08-03

### Changed

- consolidate four shipped rules into craft.md and conduct.md (6868503)
- trim Critical Rules template to sole-home lines (6361ece)

### Maintenance

- cover ruleset write, publish and commit failures, hook-merge edge cases (2e649e8)
- bump actions/setup-go from 6.5.0 to 7.0.0 (ffbbdf9)
- bump softprops/action-gh-release from 3.0.1 to 3.0.2 (54ec3b4)
- bump actions/checkout from 7.0.0 to 7.0.1 (900564a)
- rename release-notes skill to workshop-notes (896cfc7)

## [v0.28.0] - 2026-08-01

### Added

- add pk init to make a repository plankit-shaped (134d997)
- add --no-setup to shape a repo for release management only (a522d92)

## [v0.27.0] - 2026-07-27

### Added

- pass VERSION/TAG to release hooks and add prePush slot (f6a9707)

## [v0.26.1] - 2026-07-19

### Fixed

- report managed files as unchanged when nothing changed (e0ecbaf)
- only rewrite and back up settings.json when it changes (69ce680)

## [v0.26.0] - 2026-07-15

### Added

- ship version-source rule (tag is the single source of truth) (99f7ee8)

### Fixed

- split commands on pipes and newlines, recognise prefixed git (ee40591)
- reject option-shaped release.branch and --at ref values (66e20aa)
- move pk pin out of the Claude-Code hook group in pk --help (3cc4287)
- make pk release push atomic and pre-check origin divergence (46ed75b)

### Security

- bump go toolchain to 1.26.5 for GO-2026-5856 (4fb3134)

### Changed

- consolidate managed-file classification into setup.Classify (9289ef5)
- share rules and skills tree walkers in internal/setup (2ffebcd)
- extract repeated managed-file name constants (526a560)

### Documentation

- state the one-way version flow in versioning.md (2ac4325)
- drop stale site/ entry from CLAUDE.md (15d295f)
- point pk-changelog hooks/versionFiles at pk pin for non-JSON files (1a181e8)

## [v0.25.2] - 2026-07-03

### Fixed

- ship skill never mints a major or proceeds on an unanswered confirmation in auto mode (f6941ae)

### Documentation

- correct hook exit-code semantics and document guard OOM crash (02d8065)

### Maintenance

- bump softprops/action-gh-release from 3.0.0 to 3.0.1 (f56b110)
- bump actions/checkout from 6.0.3 to 7.0.0 (a90d23b)
- bump actions/setup-go from 6.4.0 to 6.5.0 (9a01c45)

## [v0.25.1] - 2026-07-01

### Fixed

- escape & and < in changelog commit subjects (f175f6c)

### Documentation

- rule that all work stays on the source branch (22a5890)
- document release-branch divergence recovery (4d0e2f3)

## [v0.25.0] - 2026-06-24

### Added

- make the update notice install-aware for Homebrew (7e20146)

## [v0.24.1] - 2026-06-20

### Documentation

- cover tag-governed deploy and rollback for running services (0ab0848)

### Maintenance

- update pk-managed files for v0.24.0 (cad1706)
- notify Homebrew tap on release (9d43e64)
- add 2% threshold to codecov patch status (0109ab6)
- set 1-day retention on release artifacts (ae2ec21)
- bump actions/checkout from 6.0.2 to 6.0.3 (24c8ef9)
- bump codecov/codecov-action from 6.0.1 to 7.0.0 (c5f05a7)

## [v0.24.0] - 2026-06-12

### Added

- add internal/msg and the runtime message style rule (6281de6)
- add internal/readiness for release-readiness checks (5c3a6cc)
- pk status reports release readiness (bb5bcc2)
- failure-point hints for the missing working branch (1df8b92)
- /conventions guides the branch-strategy transition (f685cd5)

### Fixed

- advertise off modes and drop deprecated flags in pk --help (bd1c574)
- stop HTML-escaping & < > in pk-written JSON (f4fd4d5)

### Changed

- double-dash flag help and msg-standard output in cmd/pk (3ab3451)
- hook diagnostics through msg.Hookf (564db86)
- setup, teardown, status, and rules output through internal/msg (ebd7a41)
- changelog and release output through internal/msg (2572de9)

### Documentation

- sync error reference with the msg-standard output (4dc30f6)
- moving-between-setups guide; status readiness reference (9204767)

### Maintenance

- cover error paths in writePkModes/setNested/resolveMode/loadPreserveConfig (7e85b0a)

## [v0.23.0] - 2026-06-10

### Added

- namespace shipped rules under .claude/rules/plankit/ (887cd14)
- show push-guard mode in pk status (c8d1694)
- move guard/preserve modes into .pk.json; bare hook commands (c376623)

### Changed

- extract mode-validation helper in main (ed1644f)
- centralize repeated path literals in internal/paths (a719a9b)

### Documentation

- add established-repo migration guidance to adoption guide (7bbf9c9)
- document .pk.json modes; conventions skill field-merges guard (1c9169f)

### Maintenance

- recalibrate footprint to claude-fable-5; guard-eval tests the .pk.json push path (22bae88)

## [v0.22.0] - 2026-06-07

### Added

- add pk rules command (5ac6a6b)
- add push-guard dial to pk guard (9d71e9a)
- shipped-rules footprint transparency (2e7473f)

### Documentation

- add a precedence rule for resolving conflicting rules (2b62ea4)

### Maintenance

- add /review-rules skill for deep rule-set analysis (19aa8d5)
- enable push-guard (block) for plankit's own sessions (8de191e)
- add behavioral eval harness for rules and guard (evals/) (8d46fc0)
- stamp model+version into evals (f4f7d9e)

## [v0.21.1] - 2026-06-04

### Fixed

- read plan path from tool_response.filePath in preserve (cfb9f9e)

### Security

- bump Go toolchain to 1.26.4 (ebf105a)

### Changed

- move git agent-conduct out of git-discipline into model-behavior (db57507)

### Maintenance

- run the vuln scan on a daily schedule (27bcf0c)

## [v0.21.0] - 2026-06-03

### Added

- remind to run /conventions when pk setup finds no .pk.json (bf52cc7)

### Fixed

- write default .pk.json at project init so pk release uses merge flow (52d813f)
- stop /ship from honoring or provoking a guessed version (ef911e9)

### Documentation

- make release the third separate decision, trim --push repetition (70c09b7)
- add "not found by this method" debugging standard (58f1e23)

## [v0.20.3] - 2026-05-31

### Security

- scan embedded managed files for hidden characters (e81c59e)

### Documentation

- scope --push convention, exempt pk release (84abcb6)
- point agents at pk <cmd> --help, don't infer flags (b72701c)
- document contribution stance and line-ending fix (03d3065)

## [v0.20.2] - 2026-05-30

### Changed

- unify git-root resolution on RepoRoot (5acab71)
- extract setup mode inference into a testable helper (f920cc4)

### Documentation

- correct managed-skills list in CLAUDE.md (c9cf24e)

### Maintenance

- cover readPointer empty-pointer branch (5965318)
- bump codecov/codecov-action from 6.0.0 to 6.0.1 (445db4a)
- bump Go toolchain from 1.21 to 1.26.3 (fcb61cf)
- gate on govulncheck vulnerability scan (8f8fbb6)

## [v0.20.1] - 2026-05-28

### Fixed

- normalize CRLF line endings in managed file detection (58f2e1a)
- normalize backslash paths in plan preservation on Windows (dd38207)

## [v0.20.0] - 2026-05-27

### Added

- add "off" mode for --guard and --preserve flags (35b1dc6)

### Fixed

- specify bash shell for hooks and skills on Windows (0b2e54f)
- add dry-run diagnostics and tilde expansion to pk preserve (2b93cf2)

### Maintenance

- update pk-managed settings for Windows shell compatibility (f0a079e)

## [v0.19.12] - 2026-05-26

### Documentation

- add auto-preserve guidance to Working as a Team page (d3c9d9f)

### Maintenance

- exclude cmd/pk from patch coverage checks (4332a21)

## [v0.19.11] - 2026-05-26

### Fixed

- ensure install-pk.sh gets execute permissions on overwrite (96c0228)
- run lifecycle hooks and git commands from the repo root (60d5697)
- skip empty changelog when all commits are hidden or unmapped (2c39e20)

### Documentation

- add Working as a Team page (a36788a)

## [v0.19.10] - 2026-05-19

### Fixed

- guard pk changelog against duplicate runs (94cb784)

## [v0.19.9] - 2026-05-18

### Fixed

- add push-state verification and unexpected-state rules to git-discipline (bbda2e1)

### Documentation

- add changelog/release coupled-flow rule to git-discipline (f839a43)

## [v0.19.8] - 2026-05-17

### Fixed

- resolve to git root from subdirectories for status, setup, teardown (b04192c)

### Maintenance

- add codecov.yml to ignore non-Go files in coverage (f3cd23e)
- add cmd/pk to codecov ignore (CLI glue, no unit tests) (339a547)

## [v0.19.7] - 2026-05-15

### Fixed

- remove mtime-based fallback from findLatestPlan (0c77097)
- add lint to testing discipline (c89b0ee)

### Maintenance

- fix gofmt drift in preserve package (f3bfd7e)

## [v0.19.6] - 2026-05-14

### Fixed

- resolve .pk.json and file paths from git root (77a57fa)

## [v0.19.5] - 2026-05-13

### Fixed

- rename /init to /conventions, reorder steps, label trunk flow (8419a2c)

## [v0.19.4] - 2026-05-12

### Fixed

- check branch exists on origin before committing (8896ce3)
- exit plan mode before executing action skills (6e9bd97)

## [v0.19.3] - 2026-05-11

### Fixed

- suggest the right fix for pinned version mismatch (0e87bc3)
- skip non-semver tags instead of failing (ded9235)

## [v0.19.2] - 2026-05-09

### Changed

- split setup.go into focused files by provider boundary (8b0dc6b)

### Documentation

- add reference docs for .pk.json, errors, and environment variables (fcfc2d6)

## [v0.19.1] - 2026-05-08

### Fixed

- address code review findings across correctness, shared config, and DRY (55e67e7)

## [v0.19.0] - 2026-05-07

### Added

- add private repo support to new-plankit-project skill (4c5441e)

### Fixed

- restore conversational question style (2019654)
- skip SessionStart hook for dev builds (3b7016c)

### Documentation

- add skill authoring rule for conversational questions (77d6699)

## [v0.18.0] - 2026-05-06

### Added

- add auto mode to skip confirmations when dry-runs pass (b4ecf47)

### Documentation

- add versioning guide (11b7caf)

## [v0.17.0] - 2026-05-05

### Added

- add --name flag for flexible version pinning (c422baa)

### Fixed

- remove /init hint from install-pk.sh (c691c7c)

## [v0.16.3] - 2026-05-05

### Fixed

- skip baseline tag when repo has no commits (179df9d)

### Maintenance

- hint to run /init when CLAUDE.md is still the template (c4c5637)

## [v0.16.2] - 2026-05-04

### Fixed

- exit 1 when pk is not installed so Claude Code surfaces the warning (aa94a4e)

### Documentation

- reframe messaging from deterministic outcomes to narrowing the solution space (ad7fea7)

## [v0.16.1] - 2026-05-03

### Fixed

- warn when pk is not installed on local machines (57fe9fc)

### Documentation

- add adoption guide (4718081)

## [v0.16.0] - 2026-05-02

### Added

- preserve guard and preserve modes on re-run (dff2a05)
- create Critical Rules header when CLAUDE.md is missing (231ba72)

### Fixed

- pre-expand hook variables for cross-platform compatibility (5cd06ca)

### Documentation

- fix "templates" in README, restore "When the model shifts" section (1001727)

### Maintenance

- add rules for git history rewrites and rule accountability (2b451af)

## [v0.15.3] - 2026-05-01

### Documentation

- condense methodology from 14 to 9 sections (d7ba140)
- update README with best practices link and cleaner formatting (cc8f598)
- limit release-notes skill to feat, security, and breaking changes (5b9d2c0)

### Maintenance

- add RunScript coverage (2fc0909)
- tighten rules files, remove all em dashes (91632ac)
- add rules for surfacing hook outcomes and system-reminder failures (c09e0b3)

## [v0.15.2] - 2026-04-30

### Fixed

- use cmd.exe for lifecycle hooks on Windows (ca65529)

## [v0.15.1] - 2026-04-30

### Documentation

- add bullet for commit-producing automation (bbf4122)
- condense methodology and remove getting-started (511f13b)
- add silent semantic narrowing to anti-patterns (0b0fcdb)

### Maintenance

- cover prune-helper directory and skip branches (d78f904)
- add chore(deps) prefix to dependabot config (03e5b9a)
- simplify skills to /init, /preserve, and /ship (82c3118)

## [v0.15.0] - 2026-04-28

### Added

- prune skills and rules no longer in the embed set (4750772)

### Changed

- rename "legacy" to "trunk" in code + tests (334f4ea)

### Documentation

- add "discipline as the multiplier" section to methodology (9d8b5cd)
- note Esc as the keyboard interrupt in "breaking the loop" (753239f)
- document the prune-on-setup behavior (cb0c2ea)
- make /ship workflow-agnostic (caeceb8)
- rename legacy flow → trunk flow and surface both in examples (238c694)
- doc pass — Reviewing the plan + four tightenings (0ccece6)

## [v0.14.3] - 2026-04-25

### Fixed

- clear legacy $HOME/.local/bin/pk before the install gate (be2006d)

### Documentation

- explain the command -v pk gate after the legacy rm (6f8b203)
- tighten the command -v pk gate comment (2e92d71)

## [v0.14.2] - 2026-04-25

### Fixed

- install pk per-version to prevent stale-binary leak (ddc5a14)

### Maintenance

- make commit-message tip self-describing (a6e4ac3)

## [v0.14.1] - 2026-04-24

### Fixed

- fetch tags at session start so pk changelog sees history (6d94c1d)

### Documentation

- note pk changelog --undo in ship and changelog flows (88c9abb)

## [v0.14.0] - 2026-04-23

### Added

- suggest commit message after managed-file updates (ee84a5d)

### Fixed

- surface malformed hooks JSON to stderr (5a2ace9)

### Security

- verify pk binary checksum against published manifest (c30f3f4)

### Changed

- drop legacy protectedBranches config shim (82ce7c1)

### Documentation

- add "when the model shifts" section to methodology (7315fa8)
- unify (bool, error) doc-comment style (8b2b62b)

## [v0.13.1] - 2026-04-22

### Fixed

- close manual-mode race with pointer file (186d73e)
- preserve settings.json key order across pk setup (1813b68)
- preserve unknown fields on user hook objects (8b2d05d)

### Changed

- drop dry-run preview from /preserve skill (4975ffe)

### Documentation

- refresh stale enumerations (8802dca)

## [v0.13.0] - 2026-04-21

### Added

- add managed /ship skill chaining changelog and release (82492bd)

### Maintenance

- bump codecov/codecov-action from 5.5.4 to 6.0.0 (d3c2e20)
- parameterize tool slug for multi-tool repos (6147eff)

## [v0.12.0] - 2026-04-19

### Added

- nudge pk setup --baseline when no tag exists and versioned releases planned (0ec2df9)
- suggest pk setup alongside install in update notice (f423f82)
- add maintainer skill for plankit.com notes prompts (1d1d9d9)
- add maintainer skill for project scaffolding (eee9a47)

### Fixed

- detect non-git repo up front with a friendly error (247581a)
- normalize Version() output to bare semver (6460ca3)
- create and push develop at init (052d33c)
- clear error when source branch is not on origin (4fc914a)

### Changed

- split maintainer-side rules out of plankit-tooling.md (b63e73a)

### Documentation

- add branch protection ruleset template and companion guide (5e1727e)
- document repo-check heuristic in plankit-development.md (1de8eb2)

### Maintenance

- read Go version from go.mod instead of pinning in workflows (a564a66)
- apply gofmt across six files (c4e160f)
- fail make lint on gofmt drift (3fa6a16)

## [v0.11.1] - 2026-04-19

### Fixed

- soften version-tag tip and surface --at in changelog error (ed97860)

### Documentation

- add --baseline to setup options enumerations (4df4838)
- add Clarifications, Evolving pk Commands, and Tip Messages (255ce88)

### Maintenance

- remove site/ and pages.yml for repo move to plankit.com (190d0b8)

## [v0.11.0] - 2026-04-18

### Added

- continue implementation after preserving the plan (656cb34)
- add --baseline flag to anchor pk changelog (44688ed)

### Documentation

- harmonize footer label and fix rules listing (b12e4a6)
- recommend pk setup --baseline on the start page (f247dbe)
- match commit message weight to change weight (a2e865a)
- protect CHANGELOG format from tooling drift (c76943e)
- clarify tag-as-source and add monorepo example (931f06f)
- establish --push and --at flag conventions (931d425)

## [v0.10.1] - 2026-04-17

### Documentation

- update canonical URLs and og tags to plankit.com (91c3b37)

### Maintenance

- add CNAME file claiming plankit.com for GitHub Pages (6b528b0)

## [v0.10.0] - 2026-04-16

### Added

- block by default, add --ask flag for user confirmation (b4f286e)
- add plankit-tooling rule for pk-setup projects (fb6ff05)
- flag unpinned GitHub Actions and missing Dependabot config (f6cb4b8)
- add pk teardown command to remove plankit from a project (3fd5296)
- add pk status command and non-git awareness (9ce9dc0)
- split pk feature configuration into three opt-in questions (685a418)

### Fixed

- validate version argument as semver (42b6355)
- add target verification step to soft reset guidance (0576063)
- preserve unknown hook categories and hook fields during merge (97ce733)

### Documentation

- align workflow steps across site and docs (fb366aa)
- add /rollback tutorial and harden /preview (8ec000a)
- add SEO metadata, design note, and README positioning line (3b8f95d)
- add --guard option to setup examples and clarify doc update trigger (723f8e5)
- document three command layers and their flag patterns (3b9a8bd)
- restructure site with /pk home and simplified landing (1f66617)

## [v0.9.0] - 2026-04-13

### Added

- add pk pin command for automated version pinning (3073f0a)

### Fixed

- enable cgo for race detector in test target (4803a9b)

### Documentation

- add SessionStart note, PR merge example, site bootstrap tree (2670df6)
- add git pull --rebase guidance for local sync (07b1b76)

### Maintenance

- bump codecov/codecov-action (b71720b)
- bump softprops/action-gh-release from 2.6.1 to 3.0.0 (1484d2f)

## [v0.8.0] - 2026-04-13

### Added

- bootstrap pk into cloud sandboxes via SessionStart hook (5f3bc4f)

### Documentation

- add /start and /guide pages, link from landing page (d2be5e1)
- update branch references from dev to develop (a12e318)
- target dependabot at develop, merge main for releases (dae5dc2)
- add git mental model and PR merge guidance (4c0e365)

### Maintenance

- bump actions/upload-artifact from 7.0.0 to 7.0.1 (4488d0c)
- bump actions/upload-pages-artifact from 4.0.0 to 5.0.0 (183348f)
- add SessionStart hook and bootstrap script (e2c53c1)
- add CI workflow with test, lint, and Codecov coverage (878fb89)

## [v0.7.1] - 2026-04-12

### Changed

- deduplicate trailer reading, clean-tree, hooks, and config types (7c5db28)

### Documentation

- tighten review-staged example, rename review→review-code (b63c80e)
- note hook degradation on web/mobile (6455a0c)
- use human-readable URL form for Claude Code docs (764167a)
- restore verification in development-standards description (dbc3307)

### Maintenance

- enforce CGO_ENABLED=0 for pure-Go static binaries (0dc3243)

## [v0.7.0] - 2026-04-11

### Added

- implement Semver 2.0.0 spec for version parsing and comparison (7db188e)
- add showScope option to include conventional commit scope in changelog (72e2609)
- harden managed skill permissions (4bca4c6)
- add soft-reset rule for rewriting unpushed commits (149661b)
- show commit SHA and dirty state in verbose output (5da2af9)
- add --undo to unwind an unpushed release commit (1ada6cc)
- add --exclude to drop commits from the release section (677b92f)

### Fixed

- reject dirty working tree in pk changelog (faaa8a1)
- include required hookEventName in hookSpecificOutput (dee71c6)

### Changed

- extract parseRepoURL to internal/git package (283423b)
- move tag creation from pk changelog to pk release via Release-Tag trailer (6098ca6)
- migrate to hookSpecificOutput.permissionDecision (4f0b631)
- migrate to hookSpecificOutput.permissionDecision (ask) (7a5f2d6)

### Documentation

- document release workflows, squash merge warning, new flags (b51fc7e)
- rewrite plan review section, add session chaining and failure examples (c05ebc3)
- replace Franklin quote with Lakein and add HBR and Horowitz quotes (dc1afb4)
- add site/humans.txt (7d28c38)
- add command doc template and normalize command docs (b6059ea)
- add Creating skills guide (23f38a5)
- add managed-files update guidance (7157362)
- add exploration-becomes-editing example to methodology (5446a3e)
- restructure Release workflows and clarify --push scope (73847ea)
- refine site, README, and methodology (review refresh) (5829dc9)
- update command docs, skills, and README for trailer-driven release flow (0753f12)
- add two-tier verification standard to development-standards (e1fbdca)
- add /preview tutorial example to creating-skills (a64a02f)

### Maintenance

- add preserve tests for push failure, dry-run push, and Getwd fallback (dcc0e08)
- add preserve error path tests for git and directory fallback (0702042)
- add coverage for git URL formats, large hook payloads, and cache TTL boundary (0edac81)
- add guard rev-parse failure and release tag-lost-after-merge tests (687a7dc)

## [v0.6.2] - 2026-04-08

### Fixed

- error on malformed .pk.json instead of silent fallback to defaults (073afec)

### Changed

- move preRelease hook from changelog to release config (37b9e72)
- eliminate DRY violations, harden security, unify design patterns (f8b6cba)

### Maintenance

- remove pk_sha256 marker from user-managed review skill (90c198c)

## [v0.6.1] - 2026-04-08

### Fixed

- prevent ReadInput from blocking when stdin is a terminal (cc5415a)

### Documentation

- add real-world example of guidelines being ignored (5f5d183)

## [v0.6.0] - 2026-04-08

### Added

- pk release merges to release branch, bypassing guard (d408632)

### Fixed

- handle compound commands in pk guard (bd37130)

### Documentation

- add release flow and GitHub CLI commands to resources (c05588b)
- add prerequisites and update introductory flow (af50f7a)
- update site with stronger narrative and substance (60934c2)
- fix stale terminology in methodology.md (2f5e243)

## [v0.5.0] - 2026-04-07

### Added

- broaden init prompt to discover business and domain rules (d7ae137)
- default pk preserve to commit-only, add --push flag (aa039a4)
- add plan as hidden commit type in changelog config (1f80bd6)
- slim CLAUDE.md template, move guidelines to .claude/rules/ (e754db8)
- add pk guard to block git mutations on protected branches (063c834)
- ship /init as managed skill, remove inline prompt from docs (c047940)
- add project conventions and guard config for protected branches (55a993d)

### Fixed

- merge hooks instead of replacing in pk setup (4319731)
- show skill name in setup output, apply new template and hooks (eef51e4)

### Changed

- rename .changelog.json to .pk.json with nested structure (123e19c)

### Documentation

- add release skill guardrail and documentation conventions (29d6347)
- add plankit.life landing page and GitHub Pages deployment (01fadea)
- add commit/push guideline and fix convention format wording (0b0bbad)
- add Benjamin Franklin quote to site references (234de37)
- list plan as a hidden type in CLAUDE.md conventions (30381e4)
- add pk guard documentation and update architecture (1330f1b)
- add resources.md for external references (01209af)
- add rules conversation with Claude Code self-assessment (a48e4f6)
- fix completeness and consistency across pk command docs (3e0adcd)

## [v0.4.0] - 2026-04-06

### Added

- use plan: commit type for preserved plans, exclude from changelog (26b1e6d)
- add --dry-run to pk preserve (32898aa)
- add additionalContext to notify hook and elevate grep-before-done guideline (ca86724)

### Fixed

- force IPv4 in update checker to avoid AAAA DNS timeouts (c5f743b)
- correct version ldflags case in CI and clean up code review findings (96e6790)
- use %v for all error formatting in release.go (6128e2d)

### Changed

- simplify plan commit message to just the title (ac13310)
- remove templates and non-core skills (init, review) (a3d29f9)

### Documentation

- restructure methodology and rewrite plan review section (aeb4449)
- add dogfooding term to methodology (a1095b7)
- document duplicate sequence numbers in team usage (657f181)

### Maintenance

- bump actions/upload-artifact from 4.6.2 to 7.0.0 (023ac22)
- bump actions/download-artifact from 4.3.0 to 8.0.1 (4fd4858)
- bump actions/checkout from 4.3.1 to 6.0.2 (386b3a0)
- remove plan files for re-commit with plan: type (411b2bf)
- bump actions/setup-go from 5.6.0 to 6.4.0 (5e7752c)
- ignore stray pk binary in project root (194be67)

## [v0.3.0] - 2026-04-05

### Added

- add --verbose flag to pk version for build details (1c82c00)
- add universal CLAUDE.md, /init skill, managed file protection, and command docs (1ea9324)

### Fixed

- remove duplicate changelog section and guard against duplicate ref links (0e623a1)
- pin GitHub Actions to commit SHAs and add Dependabot for actions (6e34030)
- default preserve mode to manual (opt-in for auto) (5bafe8f)
- add push hint to no-tags error message in pk changelog (4ba0936)

### Documentation

- warn against commits between changelog and release steps (87273a9)
- add Known Limitations section for Ultraplan compatibility (55404ef)
- clarify install-to-setup flow and reorder methodology sections (926cfd2)
- merge universal guidelines into plankit's own CLAUDE.md (74a3bee)
- add 'use what you build' section to methodology (e345d22)

### Maintenance

- add preserve compatibility tests for root home and JSON tool_response (bc71e90)
- add changelog and release skills from pk setup (8ef944e)
- update installed skills via pk setup --force (c223b4e)

## [v0.2.0] - 2026-04-04

### Added

- add comparison links to changelog and update documentation (a8d41b6)
- add pk release subcommand and template extensibility (ed70067)
- add /release skill and tighten documentation (4a3c934)

### Fixed

- use debug.ReadBuildInfo() for version in go install path (6667259)
- add dry-run preview to /changelog skill before committing (fc3b2fd)
- standardize --dry-run flag in release.sh to match pk convention (b49da72)
- use synchronous hook for manual preserve --notify mode (5a220e0)
- use Tagged instead of Released and compact reference links (38d0d6a)

### Documentation

- add changelog documentation and fix skill file consistency (4999270)
- articulate why guidelines matter for LLM-assisted development (be8f171)
- connect unbounded prompts to template constraints in methodology (5da5a5f)

### Maintenance

- release v0.2.0 (717f95a)

## [v0.1.0] - 2026-04-03

### Added

- add build/release workflow and contributing guide (132f6da)
- add project hooks, skills, and gitignore for backup files (adfca0f)
- add pk changelog command and /changelog skill (c3f48d8)

### Fixed

- add 2s HTTP timeout to update checker (b625b53)

### Changed

- embed skill files via go:embed instead of hardcoded strings (45d5824)

### Documentation

- add skills, templates, methodology docs, and README (e147405)

[v0.1.0]: https://github.com/markwharton/plankit/compare/v0.0.0...v0.1.0
[v0.2.0]: https://github.com/markwharton/plankit/compare/v0.1.0...v0.2.0
[v0.3.0]: https://github.com/markwharton/plankit/compare/v0.2.0...v0.3.0
[v0.4.0]: https://github.com/markwharton/plankit/compare/v0.3.0...v0.4.0
[v0.5.0]: https://github.com/markwharton/plankit/compare/v0.4.0...v0.5.0
[v0.6.0]: https://github.com/markwharton/plankit/compare/v0.5.0...v0.6.0
[v0.6.1]: https://github.com/markwharton/plankit/compare/v0.6.0...v0.6.1
[v0.6.2]: https://github.com/markwharton/plankit/compare/v0.6.1...v0.6.2
[v0.7.0]: https://github.com/markwharton/plankit/compare/v0.6.2...v0.7.0
[v0.7.1]: https://github.com/markwharton/plankit/compare/v0.7.0...v0.7.1
[v0.8.0]: https://github.com/markwharton/plankit/compare/v0.7.1...v0.8.0
[v0.9.0]: https://github.com/markwharton/plankit/compare/v0.8.0...v0.9.0
[v0.10.0]: https://github.com/markwharton/plankit/compare/v0.9.0...v0.10.0
[v0.10.1]: https://github.com/markwharton/plankit/compare/v0.10.0...v0.10.1
[v0.11.0]: https://github.com/markwharton/plankit/compare/v0.10.1...v0.11.0
[v0.11.1]: https://github.com/markwharton/plankit/compare/v0.11.0...v0.11.1
[v0.12.0]: https://github.com/markwharton/plankit/compare/v0.11.1...v0.12.0
[v0.13.0]: https://github.com/markwharton/plankit/compare/v0.12.0...v0.13.0
[v0.13.1]: https://github.com/markwharton/plankit/compare/v0.13.0...v0.13.1
[v0.14.0]: https://github.com/markwharton/plankit/compare/v0.13.1...v0.14.0
[v0.14.1]: https://github.com/markwharton/plankit/compare/v0.14.0...v0.14.1
[v0.14.2]: https://github.com/markwharton/plankit/compare/v0.14.1...v0.14.2
[v0.14.3]: https://github.com/markwharton/plankit/compare/v0.14.2...v0.14.3
[v0.15.0]: https://github.com/markwharton/plankit/compare/v0.14.3...v0.15.0
[v0.15.1]: https://github.com/markwharton/plankit/compare/v0.15.0...v0.15.1
[v0.15.2]: https://github.com/markwharton/plankit/compare/v0.15.1...v0.15.2
[v0.15.3]: https://github.com/markwharton/plankit/compare/v0.15.2...v0.15.3
[v0.16.0]: https://github.com/markwharton/plankit/compare/v0.15.3...v0.16.0
[v0.16.1]: https://github.com/markwharton/plankit/compare/v0.16.0...v0.16.1
[v0.16.2]: https://github.com/markwharton/plankit/compare/v0.16.1...v0.16.2
[v0.16.3]: https://github.com/markwharton/plankit/compare/v0.16.2...v0.16.3
[v0.17.0]: https://github.com/markwharton/plankit/compare/v0.16.3...v0.17.0
[v0.18.0]: https://github.com/markwharton/plankit/compare/v0.17.0...v0.18.0
[v0.19.0]: https://github.com/markwharton/plankit/compare/v0.18.0...v0.19.0
[v0.19.1]: https://github.com/markwharton/plankit/compare/v0.19.0...v0.19.1
[v0.19.2]: https://github.com/markwharton/plankit/compare/v0.19.1...v0.19.2
[v0.19.3]: https://github.com/markwharton/plankit/compare/v0.19.2...v0.19.3
[v0.19.4]: https://github.com/markwharton/plankit/compare/v0.19.3...v0.19.4
[v0.19.5]: https://github.com/markwharton/plankit/compare/v0.19.4...v0.19.5
[v0.19.6]: https://github.com/markwharton/plankit/compare/v0.19.5...v0.19.6
[v0.19.7]: https://github.com/markwharton/plankit/compare/v0.19.6...v0.19.7
[v0.19.8]: https://github.com/markwharton/plankit/compare/v0.19.7...v0.19.8
[v0.19.9]: https://github.com/markwharton/plankit/compare/v0.19.8...v0.19.9
[v0.19.10]: https://github.com/markwharton/plankit/compare/v0.19.9...v0.19.10
[v0.19.11]: https://github.com/markwharton/plankit/compare/v0.19.10...v0.19.11
[v0.19.12]: https://github.com/markwharton/plankit/compare/v0.19.11...v0.19.12
[v0.20.0]: https://github.com/markwharton/plankit/compare/v0.19.12...v0.20.0
[v0.20.1]: https://github.com/markwharton/plankit/compare/v0.20.0...v0.20.1
[v0.20.2]: https://github.com/markwharton/plankit/compare/v0.20.1...v0.20.2
[v0.20.3]: https://github.com/markwharton/plankit/compare/v0.20.2...v0.20.3
[v0.21.0]: https://github.com/markwharton/plankit/compare/v0.20.3...v0.21.0
[v0.21.1]: https://github.com/markwharton/plankit/compare/v0.21.0...v0.21.1
[v0.22.0]: https://github.com/markwharton/plankit/compare/v0.21.1...v0.22.0
[v0.23.0]: https://github.com/markwharton/plankit/compare/v0.22.0...v0.23.0
[v0.24.0]: https://github.com/markwharton/plankit/compare/v0.23.0...v0.24.0
[v0.24.1]: https://github.com/markwharton/plankit/compare/v0.24.0...v0.24.1
[v0.25.0]: https://github.com/markwharton/plankit/compare/v0.24.1...v0.25.0
[v0.25.1]: https://github.com/markwharton/plankit/compare/v0.25.0...v0.25.1
[v0.25.2]: https://github.com/markwharton/plankit/compare/v0.25.1...v0.25.2
[v0.26.0]: https://github.com/markwharton/plankit/compare/v0.25.2...v0.26.0
[v0.26.1]: https://github.com/markwharton/plankit/compare/v0.26.0...v0.26.1
[v0.27.0]: https://github.com/markwharton/plankit/compare/v0.26.1...v0.27.0
[v0.28.0]: https://github.com/markwharton/plankit/compare/v0.27.0...v0.28.0
[v0.28.1]: https://github.com/markwharton/plankit/compare/v0.28.0...v0.28.1
[v0.29.0]: https://github.com/markwharton/plankit/compare/v0.28.1...v0.29.0
[v0.29.1]: https://github.com/markwharton/plankit/compare/v0.29.0...v0.29.1
[v0.29.2]: https://github.com/markwharton/plankit/compare/v0.29.1...v0.29.2
[v0.29.3]: https://github.com/markwharton/plankit/compare/v0.29.2...v0.29.3
[v0.30.0]: https://github.com/markwharton/plankit/compare/v0.29.3...v0.30.0
[v1.0.0]: https://github.com/markwharton/plankit/compare/v0.30.0...v1.0.0
[v1.0.1]: https://github.com/markwharton/plankit/compare/v1.0.0...v1.0.1
[v1.0.2]: https://github.com/markwharton/plankit/compare/v1.0.1...v1.0.2
[v1.1.0]: https://github.com/markwharton/plankit/compare/v1.0.2...v1.1.0
[v1.2.0]: https://github.com/markwharton/plankit/compare/v1.1.0...v1.2.0
[v1.2.1]: https://github.com/markwharton/plankit/compare/v1.2.0...v1.2.1
[v1.3.0]: https://github.com/markwharton/plankit/compare/v1.2.1...v1.3.0
[v1.4.0]: https://github.com/markwharton/plankit/compare/v1.3.0...v1.4.0
[v1.5.0]: https://github.com/markwharton/plankit/compare/v1.4.0...v1.5.0
[v1.5.1]: https://github.com/markwharton/plankit/compare/v1.5.0...v1.5.1
[v1.6.0]: https://github.com/markwharton/plankit/compare/v1.5.1...v1.6.0
[v1.6.1]: https://github.com/markwharton/plankit/compare/v1.6.0...v1.6.1
[v1.6.2]: https://github.com/markwharton/plankit/compare/v1.6.1...v1.6.2
[v1.6.3]: https://github.com/markwharton/plankit/compare/v1.6.2...v1.6.3
[v1.7.0]: https://github.com/markwharton/plankit/compare/v1.6.3...v1.7.0
[v1.7.1]: https://github.com/markwharton/plankit/compare/v1.7.0...v1.7.1
[v1.7.2]: https://github.com/markwharton/plankit/compare/v1.7.1...v1.7.2
[v1.8.0]: https://github.com/markwharton/plankit/compare/v1.7.2...v1.8.0
[v1.8.1]: https://github.com/markwharton/plankit/compare/v1.8.0...v1.8.1
[v1.8.2]: https://github.com/markwharton/plankit/compare/v1.8.1...v1.8.2
[v1.8.3]: https://github.com/markwharton/plankit/compare/v1.8.2...v1.8.3
[v1.9.0]: https://github.com/markwharton/plankit/compare/v1.8.3...v1.9.0
[v1.10.0]: https://github.com/markwharton/plankit/compare/v1.9.0...v1.10.0
[v1.10.1]: https://github.com/markwharton/plankit/compare/v1.10.0...v1.10.1
[v1.10.2]: https://github.com/markwharton/plankit/compare/v1.10.1...v1.10.2
[v1.10.3]: https://github.com/markwharton/plankit/compare/v1.10.2...v1.10.3
[v1.10.4]: https://github.com/markwharton/plankit/compare/v1.10.3...v1.10.4
[v1.10.5]: https://github.com/markwharton/plankit/compare/v1.10.4...v1.10.5
[v1.11.0]: https://github.com/markwharton/plankit/compare/v1.10.5...v1.11.0
[v1.11.1]: https://github.com/markwharton/plankit/compare/v1.11.0...v1.11.1

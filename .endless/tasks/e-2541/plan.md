# Brief

Discuss the requirements with Mike before anyone decides to plan the work. Do not design the implementation or file implementation tasks in this brainstorm.

The input is E-2654's outcome: a survey of how CLIs and libraries present help, and section 5, which sets out one option for configuring help. That outcome is input, not settled authority. The questions below are open for Mike to answer.

## Terms used below

- **Theme**: a JSON file that controls how help looks.
- **Template**: a Go `text/template` file that lays out one kind of help page, such as root help, command help or an error.
- **Help level**: how much detail a help page shows.
  - **Brief**: summary, usage, the most important flags and one example.
  - **Standard**: everything not marked advanced or hidden.
  - **Full**: adds long text, advanced items and every example.
- **Override directory**: a directory where go-cliutil looks for a user's or project's templates or themes before it falls back to the app's own or the built-in ones.
- **Help settings**: the user-changeable part of help configuration, stored under the `help` property of the app's config file.

## Settled by Mike (2026-11-19, in the E-2654 session)

- Help settings are a `help` property inside the app's own config file (`$HOME/.config/<slug>/config.json`, with project config in `./.<slug>/`). There is no separate help config file.
- Each theme is a separate file, `$HOME/.config/<slug>/themes/<name>.json`, in JSON.
- go-cliutil exports a `HelpSettings` struct. The app embeds it in its config type under `help`, and go-cliutil reads it through `HelpSettingsGetter { HelpSettings() HelpSettings }`, because go-cfgstore imports go-cliutil and not the other way round.
- The goal is for go-cliutil to have the most feature-rich help of any Go CLI library, without skimping on features.

## Decided without asking (object if any is wrong)

- Help that the user asked for goes to stdout and exits 0. Usage errors go to stderr.
- Color is off when stdout is not a TTY or `NO_COLOR` is set, and `FORCE_COLOR` turns it on.
- "Did you mean" suggestions are on by default for commands, flags, flag values and help topics, and an app can turn them off.
- The app decides whether users may override templates, and by default they may. The app keeps control when it needs it, and users get full control otherwise.
- A command's usage line is generated from its `ArgDef`s and flags, unless the app sets `Usage`, which then replaces the generated line. This is correct by default and still lets the app write usage the definitions cannot express.

## Open questions

### Q1. How much ships in the first release?

| Option | Pros | Cons |
|---|---|---|
| A. Everything in E-2654 section 5 at once | One design pass; the template data model is designed once, so no later changes break templates | Nothing ships until all of it is done; one very large change to review and land |
| B. In stages: first templates, themes, help settings, help levels, groups, topics, errors and suggestions; later man, Markdown and JSON output, search and tree view | Usable help ships sooner; each stage can be reviewed on its own | Later stages may add fields to the template data, which could break templates that users or apps have already overridden (see Q4) |
| C. Minimal: today's help moved to templates, plus themes | Ships soonest | Falls well short of the feature-rich goal; most of the work is still to come |

**Recommendation:** B.

### Q2. What may a theme change?

| Option | Pros | Cons |
|---|---|---|
| A. Appearance only: color, emphasis, heading case, glyphs, marker text such as `(default: x)` | Switching themes can never hide information; any theme works with any app | A theme cannot give a man-page or boxed-panel layout unless that layout is reachable through marker text and glyphs alone |
| B. Appearance and which sections appear, and in what order | A theme can reproduce layouts such as kubectl's (usage last) | A user's theme could hide information the app relies on users seeing, such as required flags |
| C. A theme may also ship its own templates | A theme can restyle help completely | A theme becomes code that must keep up with the template data model (Q4); themes are no longer simple JSON |

**Recommendation:** A, with layout changes made through template overrides instead.

### Q3. How do the built-in templates reach disk, and are the copies on disk used?

| Option | Pros | Cons |
|---|---|---|
| A. Only when asked, with `help --export-templates`, into the override directory | Writes no file the user didn't ask for | Users who never run the command never see the templates |
| B. Written automatically to a reference directory that go-cliutil never reads, and refreshed when the app version changes; to customize, a user copies a file into the override directory | Templates are always on disk to read and learn from, and always current | Writes files the user didn't ask for, on every app that uses go-cliutil |
| C. Written automatically into the override directory | Templates are on disk with no step for the user | Every copy overrides the built-in, so users silently stop getting template fixes when the app upgrades |

**Recommendation:** B, with A's command as well, for exporting to a chosen directory.

### Q4. What happens when an overridden template no longer fits a newer template data model?

| Option | Pros | Cons |
|---|---|---|
| A. Run it; if it fails, warn and use the built-in template | Help always prints | A template that runs but shows wrong or missing data gives no warning |
| B. Each template declares the data-model version it was written for; a mismatched major version is skipped with a warning, and the built-in template is used | Catches templates that would run but show stale data | The template author must keep a version header up to date |
| C. Fail with an error | The problem is impossible to miss | Help, the thing a confused user reaches for, stops working |

**Recommendation:** B, also falling back as A does when a template fails at run time.

### Q5. Which help settings may users change by default?

| Option | Pros | Cons |
|---|---|---|
| A. All of them | Most user control | A user can turn off information the app counts on showing, such as env var names or deprecation markers |
| B. Presentation only: theme, color, width, pager and help level; the app can open more | Users keep control of how help looks; the app keeps control of what it says | Users who want, for example, defaults always shown need the app to open that setting |
| C. None unless the app opens them | The app has full control | The theme setting stays closed unless every app opens it |

**Recommendation:** B.

### Q6. Which command-line flags does help add to every app?

| Option | Pros | Cons |
|---|---|---|
| A. Plain names: `--color`, `--format`, `--no-pager`, `--theme` | Short and familiar | Takes flag names that apps commonly want for their own purposes (`--format`, `--color`) |
| B. Prefixed names: `--help-format`, `--help-theme`, `--help-width`, plus `--no-pager` and `--color` only if the app opts in | No collision with an app's own flags | Longer to type |
| C. No flags; settings come only from env vars and config | Adds nothing to any app's flag set | No way to change a setting for a single run without an env var |

**Recommendation:** B.

### Q7. Should `-h` and `--help` differ?

| Option | Pros | Cons |
|---|---|---|
| A. Both show the Standard level | Matches most tools and clig.dev ("don't overload -h"); simple to explain | No quick short form |
| B. `-h` shows Brief and `--help` shows Standard (as in clap and git) | Quick reference and full help are each one flag away | Users who expect the two to match get less than they wanted from `-h` |
| C. The app chooses, and the default is A | Each app picks what suits it | Two go-cliutil apps can behave differently |

**Recommendation:** C.

### Q8. Which fields hold a command's one-line text and its longer text?

Today `Description` is the one line that appears in command lists.

| Option | Pros | Cons |
|---|---|---|
| A. Keep `Description` as the one-line summary, and add `Details` for the paragraphs shown in Standard and Full help | Existing apps render as before | The name `Description` for a one-line summary differs from cobra and urfave, where it means the long text |
| B. Add `Summary` for the one line, and make `Description` the paragraphs | Matches what the names mean in other libraries | Every existing app's descriptions move from command lists into the body until each app is updated |

**Recommendation:** A.

### Q9. How does a user ask for help on a single flag? (ROADMAP item 3)

| Option | Pros | Cons |
|---|---|---|
| A. `help <cmd> --<flag>` only | Matches ROADMAP; unambiguous | Users already typing `<cmd> --help` have to start over |
| B. A, plus `<cmd> --help --<flag>` | Works from either starting point | none |
| C. B, plus `<cmd> --<flag> --help` | Works from wherever the user is | Ambiguous for a flag that takes a value: `--strategy --help` might mean the value `--help` |

**Recommendation:** B.

### Q10. May help text contain markup?

| Option | Pros | Cons |
|---|---|---|
| A. Plain text only | What the author writes is what prints | No tables or themed emphasis inside descriptions |
| B. A small subset of Markdown (`**bold**`, `` `code` ``, lists, pipe tables), turned on per app | Tables and emphasis that follow the theme; existing apps are unaffected | go-cliutil needs a small renderer |
| C. That Markdown subset, on by default | Every app gets it | Literal `*` and `` ` `` in existing help text change meaning |

**Recommendation:** B.

### Q11. How does go-cliutil produce color and detect the terminal?

| Option | Pros | Cons |
|---|---|---|
| A. Its own small ANSI code on top of `golang.org/x/term`, which is already a dependency | No new dependencies for apps | go-cliutil has to do its own light/dark detection and color downgrading |
| B. Charm's lipgloss and colorprofile, as fang does | Light/dark detection, color downgrading and box drawing already work | Every app that uses go-cliutil inherits Charm's dependency tree |

**Recommendation:** A.

### Q12. Does help use a pager?

| Option | Pros | Cons |
|---|---|---|
| A. Yes, for Full level, only on a TTY when the output is taller than the screen, using `$<APP>_PAGER`, then `$PAGER`, then `less -FIRX` | Long help stays readable | Starting an external process; Windows has no `less` by default |
| B. Never | Output always goes straight to the terminal | Full-level and man-page help scroll off the screen |

**Recommendation:** A, falling back to no pager when none is found.

### Q13. Is shell completion part of this help system?

| Option | Pros | Cons |
|---|---|---|
| A. Yes, in this epic | One command model serves help and completion from the start | Widens an already large epic |
| B. A separate task under E-2653, after the help data model settles | Completion builds on the settled data model | Some registration fields that only completion needs may be added later |
| C. Outside E-2653 altogether | Keeps the epic on help | Completion has no home |

**Recommendation:** B.

### Q14. Should every help page be available as JSON (`--help-format json`)?

| Option | Pros | Cons |
|---|---|---|
| A. Yes, with a versioned schema | Docs sites and tools can use help as data | The schema becomes public API that needs versioning |
| B. Yes, marked experimental, with no compatibility promise | Ships the feature without committing to the schema | Tools built on it may break |
| C. No | none | Loses a feature that no surveyed Go library has |

**Recommendation:** A, using the same version as the template data model (Q4).

### Q15. What exit code do usage errors use?

`exit_codes.go` uses 1 for parse errors and 2 for configuration loading errors.

| Option | Pros | Cons |
|---|---|---|
| A. Keep 1 | Consistent with go-cliutil's existing exit codes | Differs from the Go `flag` package, clap and POSIX tools, which use 2 |
| B. 2 | Matches the `flag` package and clap | 2 already means a configuration loading error in go-cliutil |
| C. The app chooses, and the default is 1 | Apps can match their own conventions | Two go-cliutil apps can use different codes for the same error |

**Recommendation:** A.

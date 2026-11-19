# Survey: how CLIs and CLI libraries shape help

Sections 1 to 4 report what exists and make no recommendation. Section 5, added at Mike's request on 2026-11-19, sets out one possible configuration for go-cliutil. Sections 1 to 4 draw on three sources, gathered on 2026-11-19:

- **18 installed CLIs, run for real.** These are docker, go, kubectl, gh, git, helm, hugo, just, uv, aws, zig, brew, bun, npm, swift, curl, ffmpeg and bsdtar. Each was captured off a TTY and again under a pseudo-TTY, to see color and pager behavior.
- **10 Go libraries, read in source.** These are stdlib `flag`, pflag, cobra v1.10.2, fang v1.0.0, urfave/cli v2.27.6 and v3.5.0, go-flags v1.6.1, kong v1.17.0, kingpin v2.4.0 and ff v4 beta. Each was also run with a small sample app (the same demo app built in each library) to capture its default output.
- **Other ecosystems and published standards.** Rust (clap, argh, bpaf, ripgrep), Zig (zig itself, zig-clap), Python (argparse 3.14, click, rich-click, typer), Node (commander, yargs, oclif), Swift ArgumentParser, .NET System.CommandLine, POSIX, GNU, docopt, clig.dev, man-pages(7) and 12-Factor CLI. Python, Node, Swift and Zig were run locally. The Rust facts come from docs and source, because cargo is not installed.

The raw captures and sample programs were kept only in the session's temporary scratchpad, and are not part of this outcome.

---

## 1. What is common (the de facto standard)

1. **Section order.** Almost every tool prints help in this order: a usage line, a description, arguments, flags/options, and subcommands. It then ends with an epilog or footer.
   - Cobra puts examples before commands: Usage, Aliases, Examples, Available Commands, Flags, Global Flags, Additional help topics, footer.
   - urfave uses man-style section names: NAME, USAGE, DESCRIPTION, COMMANDS, OPTIONS.
2. **Invocation.** Every tool here except aws generates `-h`/`--help` automatically. Tools with subcommands also accept `help`, `help <cmd>` and `<cmd> --help`. clig.dev and 12-Factor both ask for all of these forms.
   - Cobra, clap, Swift, commander, kingpin and urfave add the `help` command for you.
   - kong, go-flags, ff and the stdlib do not.
3. **Usage notation follows POSIX and docopt.** `[optional]`, `<placeholder>`, `...` for repetition and `a|b` for alternatives.
4. **Flags are listed in two aligned columns.** The left column is `-s, --long PLACEHOLDER`, with long-only flags indented to line up under the long names. The right column is the description, with any default appended. Docker, gh, helm, hugo, brew, curl, clap, pflag/cobra, go-flags, kong and kingpin all do this.
5. **Placeholders.** A tool either takes an explicit name (metavar, value_name, `placeholder`, `value-name`) or falls back to the type name.
   - The Go stdlib convention, also followed by pflag, cobra, urfave and ff, takes the first back-quoted word in the usage text as the placeholder.
6. **Defaults and allowed values appear inline**, and are left out when the value is the type's zero value.
7. **Visibility and naming controls.** Commands and flags can be hidden, and commands can have aliases, which are shown inline or in an `Aliases:` section.
8. **Footer pointer.** Nearly every tool ends with a line like `Use "X <command> --help" for more information`. Many add a docs URL (docker, kubectl, gh, hugo, bun, brew, ripgrep). GNU requires bug-report and home-page lines.
9. **Streams.** `--help` writes to stdout and exits 0, as GNU requires. Usage errors write to stderr with a one-line hint and exit non-zero.

## 2. Where they differ

### 2.1 Heading style

| Style | Who |
|---|---|
| `Title Case:` | cobra (docker, kubectl, helm, hugo), clap (just, uv), commander, click, .NET, zig, bun, kong |
| `lowercase:` | argparse (`usage:`, `options:`), go (`usage:`), git |
| `UPPERCASE:` | Swift ArgumentParser, urfave/cli, ripgrep |
| `UPPERCASE` with no colon, bold on a TTY | gh, fang, ff |
| roff/man `NAME`/`SYNOPSIS` | aws, git `--help`, npm `help` |
| boxed panels | typer, rich-click |

### 2.2 How defaults, env vars and choices are shown

| Tool | Format |
|---|---|
| cobra/pflag, docker, stdlib | `(default "x")` (strings quoted), `(default 8080)` |
| clap (just, uv) | `[default: x] [env: X=] [possible values: a, b]` |
| argparse | `(default: x)`, added only by `ArgumentDefaultsHelpFormatter` |
| commander | `(choices: "a", "b", default: "a")` |
| urfave | `(default: 8080) [$PORT]` |
| go-flags | `--mode=[fast\|slow] (default: fast) [$PORT]` |
| kong, kingpin | `($PORT)`. kong shows defaults only through `${default}` in the help text, and kingpin's default template does not show them at all |
| kubectl | `--all-namespaces=false:`, with the description on the next line |
| yargs | the type, right-aligned: `[boolean]` |
| fang | ` (8080)`, with no placeholder |
| gh, brew, bun | defaults mostly not shown |

### 2.3 Placeholder vocabulary

- **A type word** (`string`, `int`, `stringArray`): cobra defaults and docker.
- **A semantic word** (`login`, `branch`, `file`): gh, hugo, and other tools that use back-quoted placeholders.
- **`<VALUE>` in angle brackets:** clap, curl, Swift, ffmpeg.
- **`=VALUE` attached to the flag:** go-flags, kingpin, bun.
- **Boolean forms:** `[=true|false]` (gh), `--[no-]x` (kong `negatable`, git, kingpin), and paired `--enable-x/--disable-x` (Swift).

### 2.4 Global and inherited flags

- **In their own section:** cobra (`Global Flags:`), gh (`INHERITED FLAGS`), docker (`Global Options:`), urfave v3 (`GLOBAL OPTIONS:`), ff (`FLAGS (parent)`).
- **Moved out of help into a separate topic:** kubectl (`kubectl options`).
- **Mixed into one list:** kong, kingpin, go-flags, fang, helm root.
- **Grouped by theme alongside other groups:** uv (`Global options:` next to `Cache options:` and `Python options:`).

### 2.5 Command grouping

- **Named groups by purpose:**
  - docker: Common, Management and Swarm.
  - gh: CORE, GITHUB ACTIONS, ALIAS, ADDITIONAL and HELP TOPICS.
  - git: task-based lowercase groups with "see also" guides.
- **Named groups by skill level:** kubectl, with "Basic Commands (Beginner)" and "(Intermediate)".
- **Library support for groups:**
  - cobra: `AddGroup`/`GroupID`, for commands only.
  - urfave: `Category`, for commands and flags.
  - kong: `group` plus `ExplicitGroups`, which carry a title and a description.
  - clap: `help_heading`/`next_help_heading`.
  - argparse: `add_argument_group`.
  - Swift: `@OptionGroup(title:)`.
  - commander: `helpGroup`.
- **Unlabeled groups separated by blank lines:** zig, bun.
- **Flat lists:** helm, hugo, uv. npm prints its commands as a wrapped comma-separated paragraph.

### 2.6 Where Usage sits

Most tools print Usage first. kubectl prints it at the bottom, after Examples and Options. gh and helm print a prose description before it. Swift prints `OVERVIEW:` and `SEE ALSO:` before it.

### 2.7 Short vs long help

A real split exists in:
- **clap:** `-h` shows `about`/`help`, and `--help` shows `long_about`/`long_help`.
- **ripgrep:** `-h` shows one line per flag, and `--help` shows the man page text.
- **git:** `-h` shows a compact list and exits 129, and `--help` opens the man page through a pager.
- **uv:** `-h` is concise, and `help <cmd>` is long and paged.
- **bun:** bare `bun` or `help` is short, and `--help` is long.
- **npm:** `-h` is quick, `-l` lists all commands, and `help` opens the man page.
- **go:** `<cmd> -h` prints only the usage line, and `go help <cmd>` prints the full page.
- **Swift:** `--help` vs `--help-hidden`.
- **kingpin:** `--help` vs `--help-long` vs `--help-man`.
- **commander and click:** `summary`/`short_help` for the parent's command list vs `description` for the command's own help.

There is no split in argparse, yargs, .NET, argh, cobra, urfave or kong (kong does have `ShortHelp` for errors).

### 2.8 Help levels and topics beyond commands

- **Help topics that are not commands:**
  - `go help gopath|environment|modules`, listed as "Additional help topics".
  - gh, in its `HELP TOPICS` section (environment, exit-codes, formatting).
  - `git help -g` for concept guides.
  - `aws help topics`.
  - cobra's "Additional help topics", which are non-runnable commands.
  - oclif's colon-namespaced "topics".
- **Help categories:** curl's `-h` deliberately prints a curated 12-flag subset and says so. `--help <category>` (`http`, `tls`, …) shows one category, and `--help all` shows everything.
- **Help levels and per-component help:** ffmpeg has `-h`, `-h long` and `-h full` (14,554 lines), and `-h encoder=libx264` shows the options for one component.
- **Help from project data:** `zig build --help` lists the steps defined by the current project's `build.zig`.

### 2.9 Customization mechanism

| Mechanism | Who |
|---|---|
| `text/template` with replaceable template strings | cobra (`SetHelpTemplate`/`SetUsageTemplate`), urfave (`AppHelpTemplate`, `CustomHelpTemplate`), kingpin (`UsageTemplate`, which ships compact, long and man variants) |
| tag-level string template | clap (`help_template` with `{usage}`, `{all-args}`, `{options}`, `{subcommands}`, `{before-help}`, …), ripgrep (`!!NAME!!` template files) |
| replaceable help or usage function | cobra `SetHelpFunc`/`SetUsageFunc`/`SetHelpCommand`, urfave `HelpPrinter`/`ShowCommandHelp` vars, kong `kong.Help(printer)`, stdlib/pflag `Usage` var |
| options struct to switch layouts | kong `HelpOptions` (`Compact`, `Tree` with three indenter styles, `FlagsLast`, `NoExpandSubcommands`, `WrapUpperBound`) |
| help as data the caller assembles | ff `ffhelp.Help []Section` with `NewFlagsSection`, `NewSubcommandsSection`, … |
| subclassing a formatter or help class | argparse `formatter_class`, click `HelpFormatter`, commander `createHelp()`/`configureHelp()`, oclif `helpClass` |
| text hooks before and after the default help | commander `addHelpText(beforeAll\|before\|after\|afterAll)`, clap `before_help`/`after_help`, argparse/click/yargs `epilog`, .NET wrapping the help action |
| fixed layout | argh, Swift, go-flags, zig, stdlib |
| help text is the parser spec | docopt, zig-clap |

**Template functions.** Each templated library exposes its own set:
- **cobra:** `rpad`, `trim`, `trimRightSpace`, `trimTrailingWhitespaces`, `appendIfNotPresent`, `gt`, `eq`. They live in one global map that `AddTemplateFunc` extends.
- **urfave:** `join`, `indent`, `nindent`, `wrap`, `offset`, `offsetCommands`, passed per call, with a `wrapAt` hook.
- **kingpin:** `Wrap`, `Indent`, `FormatTwoColumns`, `RequiredFlags`, `OptionalFlags`, `FormatAppUsage`, …, merged in through `UsageFuncs`.

**What a template can reach.** In cobra the template data is the `*Command` itself, so a template can call any exported method on it. urfave registers named sub-templates (`visibleCommandTemplate`, `visibleFlagCategoryTemplate`, …) that a custom template can include with `{{template}}`.

**Inheritance down the command tree.** cobra walks the parent chain for help and usage functions and templates, so an override on root covers the whole tree and any subcommand can override its own subtree. urfave has per-command or global templates with no inheritance. kong and kingpin configure help once per app.

### 2.10 Color and theming

- **No color:** most Go libraries (stdlib, pflag, cobra, urfave, go-flags, kong, kingpin, ff), go, docker, kubectl, helm, hugo, git, zig, curl, argh and docopt.
- **TTY-detected color that respects `NO_COLOR`:** gh, just, uv, brew and bun. Among libraries:
  - clap `Styles`: semantic slots `header`, `usage`, `literal`, `placeholder`, `error`, `valid`, `invalid`, `context` and `context_value`, plus `ColorChoice::Auto`.
  - argparse 3.14: `color=True` by default, honoring `NO_COLOR`, `FORCE_COLOR` and `PYTHON_COLORS`.
  - commander: `style*()` hooks on `Help`.
- **Named, swappable themes:**
  - **fang** (on top of cobra) has a 16-role `ColorScheme`: Base, Title, Description, Codeblock, Program, DimmedArgument, Comment, Flag, FlagDefault, Command, QuotedString, Argument, Help, Dash, ErrorHeader, ErrorDetails. It has light and dark variants through `lipgloss.LightDarkFunc` and downgrades colors to the terminal's profile.
  - **rich-click** has 100+ themes, selected by the user through the `RICH_CLICK_THEME` env var. It can restyle an unmodified click app (`rich-click tool --help`) and export help as HTML or SVG.
  - **typer** puts help in Rich panels, with named boxes set by `rich_help_panel=`.
- **Emphasis styles:**
  - brew underlines placeholders.
  - gh bolds its headers.
  - bun dims its sample arguments.
  - aws renders bold as roff overstrike.

### 2.11 Wrapping and width

- **Wraps to the terminal width:**
  - clap: up to 100 columns when not on a TTY.
  - docker: 80 columns when not on a TTY.
  - kong: `COLUMNS`, then ioctl, then 80, reflowing with `go/doc.ToText`.
  - kingpin and go-flags: terminal width.
  - fang: terminal width, capped at 120.
- **Wraps on request:** urfave (`wrapAt`), pflag (`FlagUsagesWrapped(cols)`), ff (`Rewrap`, using `stty`, default 120).
- **Hard-wrapped at 80 in the source text:** go, brew, Swift.
- **No wrapping:** cobra defaults, gh, kubectl (a 415-character usage line), helm (179-column lines), hugo, bun.

### 2.12 Pager

- **Pages on a TTY:** git `--help`, npm `help <cmd>`, uv `help <cmd>`. aws pages always.
- **Never pages:** no Cobra-based tool pages its help.
- **Guidance:** clig.dev says to page only on a TTY, with `less -FIRX`.

### 2.13 Errors, suggestions and exit codes

**Did-you-mean suggestions.**
- Present in kubectl, gh, helm, hugo (`Did you mean this?\n\t<cmd>`), git ("The most similar command is"), clap ("tip: a similar subcommand exists"), npm (the suggestion includes the command's description), brew, argparse 3.14 (`suggest_on_error`), click and commander.
- Missing from docker (it turns cobra's off), go, aws, zig, curl, Swift, bun and kingpin.
- The libraries use different algorithms:
  - cobra and kong: Levenshtein distance ≤ 2, plus prefix matching. cobra also has an explicit `SuggestFor` list.
  - urfave: Jaro–Winkler, which a build tag can compile out.
  - go-flags: Levenshtein, with distance/len < 0.5.

**Usage on error.**
- cobra prints the full usage unless `SilenceUsage` is set.
- gh and hugo print the *entire* help on an unknown command.
- urfave prints `Incorrect Usage` plus help.
- kong prints usage only when you opt in (`UsageOnError`/`ShortUsageOnError`).
- clap and just print the error, a tip, a short usage line and `For more information, try '--help'`.

**Exit code for `--help`.** Most tools exit 0. go exits 2 and writes to stderr. npm `--help` exits 1. git `<cmd> -h` exits 129. Bare `git` and bare `brew` exit 1.

**Exit code for usage errors.**
| Exit code | Who |
|---|---|
| 1 | cobra `CheckErr`, kingpin, git |
| 2 | stdlib, pflag, clap, go, curl, Swift |
| 80 | kong |
| 125 | docker, for a bad flag |
| 252 | aws |
| 3 | urfave, for an unknown help topic |

**Unknown help topic.** `gh help notatopic` and ffmpeg's unknown help level both exit **0**.

### 2.14 Output that help can also generate

- **Man pages:** cobra/doc, urfave (`ToMan`, in `cli-docs` for v3), go-flags `WriteManPage`, kingpin `--help-man`, fang's hidden `man` command, clap_mangen, `just --man`, `rg --generate man` and bpaf `render_manpage`.
- **Markdown, ReST, YAML and HTML:** cobra/doc writes Markdown, ReST and YAML. urfave writes Markdown. bpaf writes Markdown and HTML. rich-click writes HTML and SVG.
- **Shell completion from the same command model:** cobra (bash, zsh, fish, powershell, plus "active help"), urfave v3, clap_complete, kingpin, go-flags and bpaf.

## 3. Standout features

- **curl:** a deliberately curated `--help` that says it is partial, plus categories (`--help <category>`, `--help all`).
- **ffmpeg:** help levels (`-h`, `-h long`, `-h full`) and per-component help (`-h encoder=x`).
- **kubectl:**
  - Groups commands by skill level ("Beginner", "Intermediate").
  - Moves global flags out to `kubectl options`.
  - Places Examples before Options, and Usage last.
- **gh:**
  - Lists `HELP TOPICS` alongside commands.
  - Has a `LEARN MORE` footer and `EXAMPLES` with `$` prompts.
  - Uses semantic placeholders (`--base branch`).
  - Puts `INHERITED FLAGS` in its own section.
- **git:**
  - Groups commands by task, with "see also" guides.
  - Concept guides through `git help -g`.
  - `-h` gives a quick option list, and `--help` gives the man page.
- **go:** prose-style help, with "Additional help topics" alongside commands, and deliberately terse `<cmd> -h`.
- **helm:** Markdown pipe tables of env vars and per-OS paths inside `--help`.
- **bun:** a three-column command table whose example arguments are randomized on each run.
- **zig build:** help that lists the current project's own steps.
- **uv:** a concise `-h`, a long `help <cmd>` shown through a pager, and flags grouped by topic.
- **Swift:**
  - Three visibility levels; `.hidden` items show only under `--help-hidden`.
  - Describes each value of an enum.
  - Prints `SEE ALSO:` near the top.
- **clap:**
  - A tag-level template.
  - A semantic style palette.
  - `flatten_help`, which shows subcommand summaries inline.
  - `help_expected`, which panics in debug builds when an argument has no help text.
  - Generates man pages and completions from the same model.
- **ripgrep:** hand-maintained short and long help templates. The binary can emit its own man page and completions.
- **docopt and zig-clap:** the help text *is* the parser definition.
- **cobra:**
  - Template and help-function inheritance down the command tree.
  - `*Command` as the template data.
  - The richest doc generation (Markdown, man, ReST, YAML).
  - A configurable suggestion distance and `SuggestFor`.
  - Hand-written help and usage functions kept in sync with the default templates, so the default path doesn't need a template.
- **fang:** full theming for cobra, added purely through `SetHelpFunc`, plus syntax-styled usage and example blocks and a styled error box.
- **kong:** layout switches without templates, interpolation of `${default}`, `${enum}` and `${env}` in help strings, and a `HelpProvider` interface (`Help() string`) on any node.
- **ff:** help is plain data (`[]Section`) that the caller assembles, plus `fmt.Formatter` verbs for rendering one flag.
- **urfave:**
  - Categories for both commands and flags.
  - Flag-line hooks: `FlagStringer`, `FlagEnvHinter`, `FlagFileHinter`, `FlagNamePrefixer`.
  - Named sub-templates that a custom template can include.
- **kingpin:** ships several alternative templates (compact, separate-optional, long, man) and has `--help-long`.
- **go-flags:** a `choice` tag rendered as `[a|b]`, and `default-mask` to hide sensitive defaults.
- **rich-click:** user-selectable themes through an env var, and restyling for an app it did not build.
- **oclif:** a help class plugged in from `package.json` config, and topics as namespaces.
- **commander:** `addHelpText` with four positions (`beforeAll`, `before`, `after`, `afterAll`), and an option to hide help or render it in custom groups.
- **.NET:** Windows-style `/?` and `/h` aliases.
- **GNU:** a required bug-report and home-page footer.
- **clig.dev:**
  - Lead with examples.
  - Show concise help when a command is run without its required arguments.
  - Give each subcommand a link to its web docs.
  - Suggest corrections, but don't run them.

## 4. Prior art for go-cliutil's starting requirements

This section maps what exists onto the requirements in E-2653. It describes what each requirement can draw on and makes no choice among them.

| Starting requirement | Closest existing practice |
|---|---|
| Default help built from registered command info | Every library does this. The richest models are cobra (Short/Long/Example/Aliases/Groups/Hidden/Deprecated), clap (about/long_about, headings, value_name, env, possible values) and kong (tags, plus `${default}`/`${env}`/`${enum}` interpolation). |
| An app can replace help entirely | cobra `SetHelpFunc`/`SetHelpCommand` (fang relies on this), urfave `HelpPrinter`/`ShowCommandHelp` vars, kong `kong.Help(printer)`, oclif `helpClass`, stdlib `Usage` var. |
| Help rendered from text/template files | cobra, urfave and kingpin all use `text/template` strings held in variables. None of them writes its templates to disk for users to edit; that is not found anywhere in this survey. kingpin ships several alternative templates. |
| Helper functions so templates stay simple | Each library's template functions are listed in 2.9. Formatting helpers (`rpad`, `wrap`, `indent`, `FormatTwoColumns`, `RequiredFlags`) are the usual way to keep templates to loops and branches. cobra's design of passing the domain object as template data does the same job. |
| Named, user-selectable themes | fang (a 16-role `ColorScheme` with light and dark variants), clap `Styles` (semantic slots), rich-click (100+ themes, chosen by the user through an env var). Every colored tool turns color off on a non-TTY or under `NO_COLOR`. |
| Flag-specific help (ROADMAP item 3) | No surveyed library supports "help for one flag" (`help cmd --flag`). The nearest equivalents are curl `--help <category>`, ffmpeg `-h encoder=name`, Swift's per-value enum descriptions, kong `HelpProvider`, and urfave `FlagStringer`. |
| Help topics that aren't commands | go `help <topic>`, gh `HELP TOPICS`, git `help -g`, cobra "Additional help topics", oclif topics, aws `help topics`. |


---

## 5. One option for configuration

Mike asked for this section on 2026-11-19, after reading sections 1 to 4. It describes **one** way go-cliutil's help could be configured to cover everything this survey found. Its goal is the most feature-rich help system of any Go CLI library. It is input to the E-2541 brainstorm, not a settled design. Every name in it is a placeholder.

It assumes Mike's starting requirements from E-2653:
- help is built from registered data;
- an app can replace help entirely;
- help is rendered from text/template files that are embedded in the binary and can be written to disk;
- complex logic lives in helper methods, so templates stay simple;
- users can choose named themes and write their own.

The sample outputs use a fictional deploy tool, `shipit`. Its global flags are go-cliutil's own built-ins (`--verbosity`, `--quiet`, `--timeout`, `--dry-run`, `--force`), and its exit codes follow `exit_codes.go`. The samples show the built-in `classic` theme, which keeps go-cliutil's current `UPPERCASE:` headings, rendered with no color.

### 5.1 Four layers, with a clear precedence

| Layer | Who writes it | Holds |
|---|---|---|
| 1. Registration data | App code | What each command, flag, argument, group and topic *is* (5.2) |
| 2. `HelpConfig` | App code | What help *shows* and how it behaves (5.3) |
| 3. Themes | go-cliutil, the app, or the user, as files | How help *looks*. A theme changes appearance only, never information (5.4) |
| 4. Templates | go-cliutil, the app, or the user, as files | How each kind of help page is *laid out* (5.5) |

The dividing line between config and themes:
- A **`HelpConfig` setting decides what information appears**: defaults, env vars, the global-flag section, and so on.
- A **theme decides how that information looks**: color, emphasis, heading case, colons, glyphs, brackets around placeholders, indentation and panels.
- So switching themes never hides a fact, and a user can choose any theme without the app's say-so.

When the same setting is set in several places, the first one found wins:
1. A command-line flag (`--color`, `--no-pager`, `--help-theme`).
2. An env var (`SHIPIT_HELP_THEME`, `NO_COLOR`, `FORCE_COLOR`, `COLUMNS`, `SHIPIT_PAGER`, `PAGER`).
3. The `help` property in the project's config, `./.shipit/config.json`.
4. The `help` property in the user's config, `$XDG_CONFIG_HOME/shipit/config.json`.
5. The app's `HelpConfig`, set in code.
6. go-cliutil's built-in defaults.

The app chooses which settings users may override (`UserPrefs.Allow`). Theme, color, width, pager and level are open to users by default.

#### 5.1.1 Where help settings and themes live (Mike, 2026-11-19)

**Help settings are a property of the app's own config file**, not a separate file. Each `HelpConfig` setting a user may change maps to a JSON property under `help`. go-cfgstore layers project config over user config, and the `help` property takes part in that layering like any other key:

```json
{
  "profile": "work",
  "help": {
    "theme": "solarized",
    "color": "auto",
    "width": 100,
    "pager": { "mode": "auto", "command": "less -FIRX" },
    "levels": { "shortFlag": "brief" },
    "values": { "defaults": "always", "env": true, "configKey": true },
    "globalFlags": { "subcommands": "topic" },
    "errors": { "usageOnError": "short" },
    "accessible": false
  }
}
```

- **Allowed keys.** A key the app has not opened up in `UserPrefs.Allow` is ignored with a warning, and so is an unknown key. `help --config` prints the settings in effect and says where each one came from (default, app, user file, project file, env or flag).
- **Directory.** go-cfgstore puts the user's config at `$XDG_CONFIG_HOME/<slug>/` (default `$HOME/.config/<slug>/`, with no leading dot) and the project's at `./.<slug>/`. Mike confirmed this layout on 2026-11-19. The leading dot belongs only to the per-project directory.
- **Dependency direction (Mike agreed, 2026-11-19).** go-cfgstore imports go-cliutil (`cliutil_config.go`), so go-cliutil cannot import go-cfgstore. go-cliutil therefore exports a plain `HelpSettings` struct with JSON tags. The app embeds it in its own config type (`Help cliutil.HelpSettings `json:"help"``). Once go-cfgstore has loaded and merged the config, go-cliutil reads the settings through a one-method interface, `HelpSettingsGetter { HelpSettings() HelpSettings }`, that the config type satisfies. The name follows the `XGetter { X() }` convention of go-dt's `FilepathGetter` and go-rfc9457's `ContentGetter`.

**Themes are separate files**, one theme per file, named after the theme:

```
$HOME/.config/shipit/
├── config.json             ← has the "help" property
├── themes/
│   └── solarized.json      ← user theme "solarized"
└── templates/
    └── command.gotmpl      ← user override of the "command" template
./.shipit/themes/team.json  ← optional project theme, shared through the repo
```

Theme lookup follows the same order as templates:
1. the project's `./.<slug>/themes/`;
2. the user's `<config dir>/<slug>/themes/`;
3. the app's embedded themes;
4. go-cliutil's built-in themes.

Templates move to a matching `templates/` directory beside `themes/`.

**Themes are JSON.** JSON comes out ahead here, not just as the tie-break:
- `encoding/json` (v2 under Go 1.27) is in the standard library. TOML or YAML would add a third-party dependency to go-cliutil, and every app inherits that dependency.
- App config is already JSON, so a user edits one format for both.
- JSON's weakness is that it has no comments, and a user learning from a theme file wants them. Three things make up for that:
  - every theme carries a `$schema` URL, which gives editors completion and hover docs for each role;
  - `help --export-theme NAME` writes a built-in theme out as a commented starting point, using `"//"` keys that the loader ignores;
  - `help themes` documents every role.
- Against the alternatives:
  - TOML would read better for the flat role tables and does allow comments, but needs a dependency.
  - YAML needs a dependency, is sensitive to indentation, and coerces some values (`no` becomes `false`). Those are poor traits for a file meant to be hand-edited.

### 5.2 Registration data (additions to `CmdBase`, `FlagDef` and `ArgDef`)

```go
// On CmdBase (Name, Usage, Description, Examples, Order, Hide already exist).
Summary      string        // one line, used in command lists (commander .summary, click short_help)
Description  string        // existing: the paragraph shown in standard help
Details      string        // long help only (clap long_about); may hold markdown-lite (5.3.6)
Aliases      []string      // shown inline "(d, ship)" and/or in an ALIASES section
GroupID      string        // a CmdGroup.ID (cobra GroupID, urfave Category)
Visibility   Visibility    // Default | Essential | Advanced | Hidden | Private (Swift + curl)
Deprecated   *Deprecation  // {Message, Replacement, RemovedIn}; marked in lists, warned on use
Experimental bool          // marked in lists, may be gated behind a level
SuggestFor   []string      // extra words that suggest this command (cobra SuggestFor)
SeeAlso      []string      // command paths, topic names or URLs (Swift SEE ALSO, man SEE ALSO)
DocsURL      string        // per-command web docs (clig.dev); may come from a URL template
ExitCodes    []ExitCodeDoc // {Code, Meaning}, per command; merged with app-wide codes
Notes        []Note        // {Title, Body} extra sections, e.g. "CAVEATS"
Since        string        // version the command was added in
HelpFunc     HelpFunc      // replaces help for this command and its subtree
HelpTemplate string        // template name override for this command's subtree
Rows         RowsProvider  // runtime rows: plugin commands, project-defined steps (zig build)

// On Example (Descr, Cmd already exist).
Output  string // optional expected output, shown in Full help
Level   Level  // Brief | Standard | Full: which help level shows it
Tags    []string

// On FlagDef (Name, Shortcut, Usage, Required, Default*, Example already exist).
Placeholder string        // metavar; otherwise a back-quoted word in Usage, then the fallback (5.3.3)
Details     string        // long help, shown by --help at Full level and by flag help
GroupID     string        // a FlagGroup.ID (curl categories, uv topical groups)
Visibility  Visibility    // Essential flags make up the curated -h list (curl)
Deprecated  *Deprecation
Env         []string      // env vars that set this flag; shown as [$X] and in the environment topic
ConfigKey   string        // config-file key that sets this flag; shown on request
Choices     []Choice      // {Value, Summary}: enum values with per-value help (Swift, fang)
DefaultText string        // shown in place of the computed default ("current branch")
Sensitive   bool          // hide the default value (go-flags default-mask)
Negatable   bool          // accept --no-x; display follows Placeholders.BoolStyle
SuggestFor  []string
Since       string
HelpFunc    func(HelpContext) error // ROADMAP item 3: help for this one flag

// On ArgDef: Placeholder, Details, Choices, Env, Visibility, the same as FlagDef.

// App-level registrations.
type CmdGroup  struct{ ID, Title, Description string; Order int }
type FlagGroup struct{ ID, Title, Description string; Order int; Visibility Visibility }
type HelpTopic struct {
	Name, Summary string
	Aliases       []string
	GroupID       string
	Body          string        // text, or the name of a template
	Generate      func() string // or a generator (see 5.3.8)
	SeeAlso       []string
}
```

Every help page also accepts `--format text|json|markdown|man`. The JSON form is the full `HelpModel` that the templates render, so outside tools and docs sites can use help as data, as ff does.

### 5.3 `HelpConfig`, organized by survey section

#### 5.3.1 Invocation and streams (§1.2, §1.9)

```go
Invocation: InvocationConfig{
	HelpFlags:         []string{"-h", "--help"},
	HelpCommand:       "help",             // "" disables `help` and `help <cmd>`
	TrailingHelpWord:  false,              // aws style: `shipit deploy help`
	WindowsAliases:    false,              // .NET style: /? and /h
	HelpWins:          true,               // GNU and clig.dev: -h anywhere wins over other args
	Bare:              BareShowRoot,       // ShowRoot | ShowBrief | RunDefault | UsageError (git, brew, zig)
	MissingArgs:       MissingArgsConcise, // clig.dev: concise help plus error, see 5.6.6
	VersionFlags:      []string{"--version", "-V"},
	VersionCommand:    "version",
},
Streams: StreamConfig{
	Help:  Stdout,  // help that was asked for: stdout, exit 0 (GNU)
	Error: Stderr,  // usage errors and suggestions: stderr
	BareHelpStream: Stdout, BareHelpExit: 0, // go and uv use stderr and exit 2
},
```

#### 5.3.2 Defaults, env vars, choices, required and deprecated (§2.2)

```go
Values: ValueConfig{
	Defaults:     DefaultsNonZero,   // NonZero | Always | Never
	Env:          true,              // [$SHIPIT_PROFILE]
	ConfigKey:    false,             // also show "config: deploy.strategy"
	Choices:      ChoicesInline,     // Inline "[choices: a, b]" | Below | Table (with Summary per value)
	Required:     RequiredMarker,    // Marker "[required]" | UsageLineOnly | Both
	Deprecated:   DeprecatedMark,    // Hide | Mark | MarkWithReplacement
	Experimental: ExperimentalMark,
	Since:        false,
},
```

The text of each marker comes from the theme: `(default: x)` vs `[default: x]`, `[$X]` vs `($X)`, and whether markers sit inline or on the next line.

#### 5.3.3 Placeholders (§2.3, §1.5)

```go
Placeholders: PlaceholderConfig{
	Fallback:  PlaceholderUpperName, // TypeWord ("string") | UpperName ("NAME") | Semantic (back-quote, then TypeWord)
	BoolStyle: BoolPlain,            // Plain | Negatable "--[no-]x" | Paired "--x/--no-x" | Explicit "[=true|false]"
	Attach:    AttachSpace,          // Space "--x NAME" | Equals "--x=NAME"
},
```

The theme supplies the brackets: `NAME` vs `<NAME>` vs `<name>`.

#### 5.3.4 Global and inherited flags (§2.4)

```go
GlobalFlags: GlobalFlagConfig{
	Root:        GlobalSection,    // Section | Inline | NamesOnly | Topic | Omit
	Subcommands: GlobalNamesOnly,  // kubectl moves them to a topic; cobra repeats them in full
	Inherited:   InheritedSection, // flags a parent passes to its children, like gh's INHERITED FLAGS
	TopicName:   "global-options",
},
```

#### 5.3.5 Grouping, ordering and visibility (§2.5, §2.6, §2.7)

```go
Groups: GroupConfig{
	Commands:       []CmdGroup{...},
	Flags:          []FlagGroup{...},
	UngroupedTitle: "Other",
	Style:          GroupHeaded,  // Headed | BlankLine (zig, bun) | Flat
	PluginGroup:    "Plugins",    // runtime commands from Rows providers
	PluginMarker:   "",           // docker's "*"; shown with a legend if set
	ShowEmpty:      false,        // kubectl shows its empty plugins section
},
Sections: SectionConfig{
	Root:    []Section{Summary, Usage, Commands, Topics, GlobalOptions, Examples, Footer},
	Command: []Section{Summary, Usage, Aliases, Description, Arguments, Options,
	                   GlobalOptions, Examples, ExitStatus, Environment, Notes, SeeAlso, Footer},
	Group:   []Section{Summary, Usage, Subcommands, Options, GlobalOptions, Examples, Footer},
	// kubectl's order is one reorder away: {Description, Examples, Options, Usage, Footer}
	CommandSort: SortOrderThenName, // existing behavior | Name | Registration
	FlagSort:    SortRegistration,  // | Name (pflag default)
	Aliases:     AliasesBoth,       // Inline | Section | Both | None
},
```

#### 5.3.6 Short vs long help, levels and markup (§2.7, §2.8)

Help has three levels, which add to each other:
- **Brief:** Summary, Usage, Essential flags and commands, and the first example.
- **Standard:** adds Description, all Default-visibility items, Brief and Standard examples, and Exit Status.
- **Full:** adds Details, Advanced items, every example including its output, Notes and per-flag Details.

```go
Levels: LevelConfig{
	ShortFlag:   LevelStandard, // -h. Set to LevelBrief for the clap and git split
	LongFlag:    LevelStandard, // --help
	HelpCommand: LevelStandard, // `help <cmd>`. uv uses Full
	AllSwitch:   "--all",       // `help deploy --all` adds Advanced (and Full)
	HiddenSwitch:"--hidden",    // adds Hidden (Swift --help-hidden); "" disables
	BriefLimit:  6,             // curated -h when no item is marked Essential (curl)
	AdvancedHint: true,         // "4 advanced options hidden; run ... --all"
},
Markup: MarkupMarkdownLite, // Plain | MarkdownLite: **bold**, `code`, lists, pipe tables (helm), rendered by theme
```

#### 5.3.7 Help topics, categories and per-flag help (§2.8, ROADMAP item 3)

```go
Topics: TopicConfig{
	Topics:     []HelpTopic{...},
	Generated:  []Generated{EnvironmentTopic, ExitCodesTopic, GlobalOptionsTopic,
	                        ConfigTopic, ThemesTopic, TemplatesTopic},
	InRoot:     true,  // a HELP TOPICS section in root help (gh, go)
	ListCmd:    "topics", // `help topics`
	Search:     true,  // `help --search WORD` (npm help-search)
	Tree:       true,  // `help --tree` (kong Tree)
	AllList:    true,  // `help --all` at root lists every command (git help -a, npm -l)
	FlagHelp:   true,  // `help deploy --strategy` and `deploy --help --strategy`
	FlagGroups: true,  // `help deploy --flags safety` (curl --help <category>)
},
```

#### 5.3.8 Replacing help, templates and hooks (§2.9, without template functions)

```go
Templates: TemplateConfig{
	App:        appTemplatesFS, // app templates; each one overrides a built-in of the same name
	UserDir:    "",             // default: <config dir>/<slug>/templates, then ./.<slug>/templates; "-" disables
	UserOverride: true,         // whether files in UserDir win over the app's
	Export:     true,           // `help --export-templates DIR` writes every template in effect
	Text:       map[Hook]string{BeforeAll: "", Before: "", After: "", AfterAll: ""}, // commander addHelpText
},
Replace: nil, // func(HelpContext) error: replaces everything (cobra SetHelpFunc, kong Help)
```

**Lookup order for template `<name>`:**
1. The command's `HelpTemplate` override.
2. `UserDir/<name>.gotmpl`.
3. `App/<name>.gotmpl`.
4. The built-in embedded template.

Overrides on a command apply to its whole subtree, as cobra's do. `help --templates` lists each template and where it was loaded from.

#### 5.3.9 Color and themes (§2.10)

```go
Theme: ThemeConfig{
	Default:   "classic",
	App:       appThemesFS,     // app themes
	UserDir:   "",              // default: <config dir>/<slug>/themes, then ./.<slug>/themes (5.1.1)
	Color:     ColorAuto,       // Auto (TTY and not NO_COLOR) | Always | Never; FORCE_COLOR wins over Auto
	Mode:      ModeAuto,        // Auto | Light | Dark, chooses a theme's light or dark palette
	Downgrade: true,            // truecolor → 256 → 16 → none, to fit the terminal
},
```

#### 5.3.10 Width and wrapping (§2.11)

```go
Width: WidthConfig{
	Max:        100,  // clap's cap
	NonTTY:     80,   // when not on a TTY and COLUMNS is unset
	Min:        40,
	Reflow:     true, // reflow prose paragraphs (kong's go/doc.ToText); hard breaks kept with a trailing "\"
	NextLineAt: 32,   // the description moves to the next line when the flag column is wider (git, Swift)
	WrapUsage:  true, // wrap long usage lines under the first bracket (git), unlike kubectl's 415-column line
},
```

Width comes from `--help-width`, then `COLUMNS`, then the terminal's ioctl, then `NonTTY`.

#### 5.3.11 Pager (§2.12)

```go
Pager: PagerConfig{
	Mode:    PagerAuto,  // Auto: page only on a TTY, when the output is taller than the screen | Always | Never
	Levels:  []Level{LevelFull}, // which levels may page; uv and git page only their long help
	Command: "",         // "" → $SHIPIT_PAGER, $PAGER, "less -FIRX" (clig.dev)
},
```

#### 5.3.12 Errors, suggestions and exit codes (§2.13)

```go
Errors: ErrorConfig{
	Suggest:        true,
	Algorithm:      SuggestDamerauLevenshtein, // | Levenshtein | JaroWinkler, with prefix matching always on
	MaxDistance:    2,
	MaxSuggestions: 3,
	SuggestOn:      SuggestCommands | SuggestFlags | SuggestValues | SuggestTopics,
	WithSummary:    true,      // show each suggestion's summary (npm)
	UsageOnError:   UsageShort, // None | Short (usage line + pointer) | Full (cobra, gh)
	Tips:           true,      // clap-style tips, e.g. "to pass '--x' as a value, use '-- --x'"
	DeprecationWarnings: true, // on stderr, when a deprecated command or flag is used
},
ExitCodes: ExitCodeConfig{
	Help:         ExitSuccess,          // 0
	UsageError:   ExitOptionsParseError, // 1, from exit_codes.go
	UnknownTopic: ExitOptionsParseError, // not 0, unlike gh and ffmpeg
},
```

#### 5.3.13 Footer and links (§1.8)

```go
Footer: FooterConfig{
	MoreInfo:   true,                               // "Run 'shipit help <command>' ..."
	DocsURL:    "",                                  // defaults to AppInfo.InfoURL
	CmdDocsURL: "https://shipit.example.com/docs/{{.Path}}", // per command (clig.dev)
	BugsURL:    "https://shipit.example.com/issues", // GNU "Report bugs"
	Lines:      nil,
},
```

#### 5.3.14 Generated outputs (§2.14)

```go
Docs: DocsConfig{
	Man:        true,  // `help --man [cmd]` pages it now; `help --export man DIR` writes man pages
	ManSection: 1,
	Markdown:   true,  // `help --export markdown DIR`, one file per command plus an index
	JSON:       true,  // `--format json` on any help page
	Completion: []Shell{Bash, Zsh, Fish, PowerShell}, // `completion <shell>`, built from the same model
},
```

#### 5.3.15 Accessibility and quality

```go
Accessible: AccessibleConfig{
	Env:   "SHIPIT_ACCESSIBLE", // also turned on by the `plain` theme
	// When on: no box or tree glyphs, no meaning carried only by columns or color,
	// one "label: value" per line. gh documents an `accessibility` topic for this.
},
```

**`cliutil.LintHelp(app) []LintIssue`** is meant to run from an app's `test/` module, and does the job of clap's `help_expected`. It reports:
- a missing Summary;
- a Summary longer than one line;
- inconsistent final punctuation;
- an unknown `GroupID`;
- a `SeeAlso` that points nowhere;
- an example that uses an unknown command or flag;
- a placeholder that disagrees with the back-quoted word;
- a choice without a Summary when `Choices: Table` is set;
- an env var listed twice.

### 5.4 Themes

A theme is its own JSON file (see 5.1.1 for where theme files live). It has three kinds of entries:
- **roles**, which are colors and emphasis;
- **glyphs**;
- **text style**, such as heading case and the format of each marker.

**Naming and inheritance:**
- The theme's name is its file name, so the file has no `name` field that could disagree with it.
- `extends` names a parent theme, so a user theme can override just a few roles. A theme without `extends` inherits from `plain`.
- `light` and `dark` blocks are optional.

The roles are a superset of fang's 16 and clap's `Styles`. This is the built-in `classic.json`:

```json
{
  "$schema": "https://go-cliutil.example/schema/help-theme.v1.json",
  "summary": "UPPERCASE: headings, color on a TTY",
  "text": {
    "headingCase": "upper", "headingColon": true,
    "groupHeading": "{{.Title}} COMMANDS", "flagGroupHeading": "{{.Title}} OPTIONS",
    "indent": 3, "placeholder": "{{.}}", "default": "(default: {{.}})",
    "env": "[${{.}}]", "choices": "[choices: {{.}}]", "required": "[required]",
    "deprecated": "(deprecated)", "experimental": "(experimental)",
    "examplePrompt": "$ ", "exampleComment": "# "
  },
  "glyphs": { "tree": "├── │   └── ", "bullet": "•", "rule": "", "panel": "none" },
  "roles": {
    "heading": "bold", "subheading": "bold", "program": "bold", "command": "cyan",
    "alias": "dim", "flag": "green", "placeholder": "underline", "default": "dim",
    "env": "dim", "choice": "yellow", "required": "red", "deprecated": "dim strike",
    "experimental": "magenta", "description": "", "comment": "dim",
    "examplePrompt": "dim", "exampleCmd": "", "exampleOutput": "dim",
    "url": "blue underline", "code": "cyan", "error": "red bold", "errorDetail": "",
    "suggestion": "green", "tip": "yellow", "warning": "yellow bold"
  },
  "dark": { "comment": "#8a8a8a" }, "light": { "comment": "#6a6a6a" }
}
```

**A user theme, `themes/solarized.json`.** It changes only what differs from its parent:

```json
{
  "$schema": "https://go-cliutil.example/schema/help-theme.v1.json",
  "extends": "modern",
  "summary": "modern, in Solarized colors",
  "roles": { "heading": "#268bd2 bold", "flag": "#859900", "placeholder": "#b58900" }
}
```

**Built-in themes:**
- `classic`: today's go-cliutil look.
- `modern`: bold UPPERCASE headings with no colon, the gh and fang look.
- `boxed`: rounded panels, the typer and rich-click look.
- `man`: NAME, SYNOPSIS and DESCRIPTION headings with man-page emphasis.
- `compact`: title-case headings and tight spacing, the clap and cobra look.
- `plain`: no emphasis, accessible.
- `high-contrast`: bold and underline only, no hue.

**Selecting a theme:**
- for the whole run: `--help-theme NAME`;
- per user, with an env var: `SHIPIT_HELP_THEME`;
- per user or per project, in config: `"help": {"theme": "NAME"}`, or `shipit config set help.theme NAME`;
- to preview one: `shipit help deploy --help-theme modern`;
- to start a new theme from a built-in one: `shipit help --export-theme modern`, which writes `themes/modern.json` with `"//"` comments.

### 5.5 The templates

Each kind of help page has its own top-level template. Shared parts are partials that every template includes, so changing `_flag_row` changes every flag listing.

| # | Template | Shown by | Sample |
|---|---|---|---|
| 1 | `root` | `shipit`, `shipit --help`, `shipit help` | 5.6.1 |
| 2 | `root_brief` | `shipit -h` when `-h` is Brief | 5.6.2 |
| 3 | `command` | `shipit deploy --help` (leaf command) | 5.6.3 |
| 4 | `command_brief` | `shipit deploy -h` when `-h` is Brief | 5.6.4 |
| 5 | `group` | `shipit env --help` (command with subcommands) | 5.6.5 |
| 6 | `missing_args` | `shipit deploy` with a required argument missing | 5.6.6 |
| 7 | `flag` | `shipit help deploy --strategy` (ROADMAP item 3) | 5.6.7 |
| 8 | `flag_group` | `shipit help deploy --flags safety` | 5.6.8 |
| 9 | `global_options` | `shipit help global-options` | 5.6.9 |
| 10 | `all_commands` | `shipit help --all` at root | 5.6.10 |
| 11 | `tree` | `shipit help --tree` | 5.6.11 |
| 12 | `topic` | `shipit help strategies`, plus generated topics such as `environment` | 5.6.12 |
| 13 | `topics` | `shipit help topics` | 5.6.13 |
| 14 | `search` | `shipit help --search rollback` | 5.6.14 |
| 15 | `examples` | `shipit help deploy --examples` | 5.6.15 |
| 16 | `unknown_command` | `shipit deplyo` | 5.6.16 |
| 17 | `usage_error` | unknown flag, invalid value, too many arguments | 5.6.17 |
| 18 | `unknown_topic` | `shipit help nosuch` | 5.6.18 |
| 19 | `deprecation` | running a deprecated command or flag | 5.6.19 |
| 20 | `version` | `shipit --version`, `shipit version` | 5.6.20 |
| 21 | `themes` | `shipit help --themes` | 5.6.21 |
| 22 | `man` | `shipit help --man deploy`, `help --export man` | 5.6.22 |
| 23 | `markdown` | `help --export markdown`, `--format markdown` | 5.6.23 |
| — | JSON | `--format json` serializes `HelpModel`, with no template | 5.6.24 |

**Partials:** `_heading`, `_usage`, `_summary`, `_description`, `_aliases`, `_arguments`, `_arg_row`, `_options`, `_flag_row`, `_flag_markers`, `_command_list`, `_command_row`, `_topic_list`, `_global_options`, `_examples`, `_example`, `_exit_status`, `_environment`, `_see_also`, `_notes`, `_suggestions`, `_tips`, `_footer`.

**Generated topics** (`environment`, `exit-codes`, `global-options`, `config`, `themes`, `templates`) render through `topic`, using bodies that go-cliutil builds from the registry.

### 5.6 Sample outputs

#### 5.6.1 `root`: `shipit --help`
```
shipit 2.4.0 - Deploy and operate services from the command line

USAGE:
   shipit [global options] <command> [subcommand] [options] [args]

DEPLOY COMMANDS:
   deploy (d)        Deploy a build to an environment
   rollback          Roll an environment back to an earlier release
   promote           Promote a release from one environment to another

INSPECT COMMANDS:
   status            Show what is running in each environment
   logs              Stream or search service logs

CONFIGURE COMMANDS:
   env [list]        Manage environment variables for a service
   config [get]      Read and write shipit settings

OTHER COMMANDS:
   completion        Generate a shell completion script
   help              Show help for a command or topic
   version           Show version and build information

HELP TOPICS:
   environment       Environment variables shipit reads
   exit-codes        What each exit code means
   strategies        How the deploy strategies differ

GLOBAL OPTIONS:
   -v, --verbosity LEVEL   Verbosity of most output, 1 to 3 (default: 1)
   -q, --quiet             Disable most output
   -t, --timeout SECONDS   Give up after SECONDS (default: 300) [$SHIPIT_TIMEOUT]
       --dry-run           Show what would happen without doing it
   -f, --force             Proceed despite warnings

EXAMPLES:
   # Deploy the latest build to staging
   $ shipit deploy staging

   # Show help for one command
   $ shipit help deploy

Run 'shipit help <command>' for more on a command, or 'shipit help <topic>'.
Docs: https://shipit.example.com/docs
Report bugs: https://shipit.example.com/issues
```

#### 5.6.2 `root_brief`: `shipit -h` (`Levels.ShortFlag: LevelBrief`)
```
shipit - Deploy and operate services from the command line

USAGE:
   shipit [global options] <command> [args]

COMMON COMMANDS:
   deploy      Deploy a build to an environment
   rollback    Roll an environment back to an earlier release
   status      Show what is running in each environment
   logs        Stream or search service logs

Run 'shipit --help' for all 10 commands, topics and options.
```

#### 5.6.3 `command`: `shipit deploy --help`
```
Deploy a build to an environment

USAGE:
   shipit deploy [options] <environment> [<build>]

ALIASES:
   shipit d, shipit ship

DESCRIPTION:
   Deploy uploads a build and switches traffic to it using the chosen
   strategy. With no <build>, deploy uses the newest successful build of
   the current branch.

   Deploy waits for health checks to pass before it reports success. Use
   --no-wait to return as soon as the rollout starts.

ARGUMENTS:
   environment   Target environment: staging, production, or a preview name
   build         Build ID or tag (default: newest build of current branch)

ROLLOUT OPTIONS:
   -s, --strategy NAME      Rollout strategy (default: rolling)
                            [choices: rolling, blue-green, canary]
       --canary-percent N   Traffic share for a canary rollout (default: 10)
       --no-wait            Return when the rollout starts

SAFETY OPTIONS:
   -y, --yes                Skip the confirmation prompt
       --health-timeout D   Fail if not healthy within D (default: 10m)
                            [$SHIPIT_HEALTH_TIMEOUT]
       --token TOKEN        API token (default: hidden) [$SHIPIT_TOKEN]
       --push               Upload the build first (deprecated: use 'shipit
                            upload')

   4 advanced options hidden; run 'shipit help deploy --all' to see them.

GLOBAL OPTIONS:
   --verbosity, --quiet, --timeout, --dry-run, --force
   Run 'shipit help global-options' for details.

EXAMPLES:
   # Deploy the newest build to staging
   $ shipit deploy staging

   # Send 25% of production traffic to a tagged build
   $ shipit deploy production v2.4.0 --strategy canary --canary-percent 25

EXIT STATUS:
   0   Deployed and healthy
   1   Bad flag or argument
   4   Health checks failed; traffic was not switched

SEE ALSO:
   shipit rollback, shipit status, shipit help strategies
   https://shipit.example.com/docs/deploy
```

#### 5.6.4 `command_brief`: `shipit deploy -h`
```
Deploy a build to an environment

USAGE:
   shipit deploy [options] <environment> [<build>]

OPTIONS:
   -s, --strategy NAME   Rollout strategy (default: rolling)
   -y, --yes             Skip the confirmation prompt

EXAMPLE:
   $ shipit deploy staging

Run 'shipit deploy --help' for all options, or 'shipit help deploy --strategy'.
```

#### 5.6.5 `group`: `shipit env --help`
```
Manage environment variables for a service

USAGE:
   shipit env <subcommand> [options]

SUBCOMMANDS:
   list (ls)     List variables for a service
   set           Set one or more variables
   unset (rm)    Remove variables
   diff          Compare variables between two environments (experimental)

OPTIONS:
       --service NAME   Service to act on (default: from shipit.json)

EXAMPLES:
   $ shipit env set staging LOG_LEVEL=debug

Run 'shipit help env <subcommand>' for more on a subcommand.
```

#### 5.6.6 `missing_args`: `shipit deploy` (stderr, exit 1)
```
error: deploy needs an <environment>

USAGE:
   shipit deploy [options] <environment> [<build>]

EXAMPLE:
   $ shipit deploy staging

Run 'shipit deploy --help' for more.
```

#### 5.6.7 `flag`: `shipit help deploy --strategy`
```
shipit deploy --strategy, -s NAME

   Rollout strategy for the deploy. Each strategy trades speed against the
   extra capacity it needs while both builds run.

   default:   rolling
   env:       SHIPIT_STRATEGY
   config:    deploy.strategy
   since:     2.0

CHOICES:
   rolling      Replace instances in batches; needs no extra capacity
   blue-green   Start a full new set, then switch all traffic at once
   canary       Send --canary-percent of traffic to the new build first

EXAMPLES:
   $ shipit deploy production --strategy blue-green

SEE ALSO:
   shipit help strategies
```

**A flag with its own `HelpFunc`**, the ROADMAP item 3 use case: `shipit help logs --columns`.
```
Columns for 'shipit logs --columns'

   NAME      WIDTH   DESCRIPTION
   time      24      Event timestamp, RFC 3339
   level     5       debug, info, warn or error
   service   16      Service that wrote the line
   msg       *       Message text; takes the remaining width
```

#### 5.6.8 `flag_group`: `shipit help deploy --flags safety`
```
shipit deploy: SAFETY OPTIONS

   -y, --yes                Skip the confirmation prompt
       --health-timeout D   Fail if not healthy within D (default: 10m)
       --max-unhealthy N    Abort when N instances fail checks (default: 1)
       --token TOKEN        API token (default: hidden) [$SHIPIT_TOKEN]

Other groups: rollout, advanced. Run 'shipit help deploy --flags all' for every option.
```

#### 5.6.9 `global_options`: `shipit help global-options`
```
GLOBAL OPTIONS

   These options work with every shipit command.

   -v, --verbosity LEVEL   Verbosity of most output, 1 to 3 (default: 1)
   -q, --quiet             Disable most output
   -t, --timeout SECONDS   Give up after SECONDS (default: 300) [$SHIPIT_TIMEOUT]
       --dry-run           Show what would happen without doing it
   -f, --force             Proceed despite warnings

HELP OPTIONS:
   -h, --help              Show help (add --all for advanced items)
       --help-theme NAME   Theme for this run (default: classic) [$SHIPIT_HELP_THEME]
       --color WHEN        auto, always or never (default: auto)
       --no-pager          Never page long help
       --format FORMAT     text, json, markdown or man (default: text)
```

#### 5.6.10 `all_commands`: `shipit help --all`
```
ALL COMMANDS

DEPLOY:
   deploy (d, ship)    Deploy a build to an environment
   rollback            Roll an environment back to an earlier release
   promote             Promote a release from one environment to another

CONFIGURE:
   env list (ls)       List variables for a service
   env set             Set one or more variables
   env unset (rm)      Remove variables
   env diff            Compare variables between environments (experimental)
   config get          Print a setting
   config set          Change a setting

PLUGINS:
   db                  Database helpers (from shipit-db on PATH)

ADVANCED:
   debug bundle        Collect a support bundle

DEPRECATED:
   push                Use 'shipit upload' (removed in 3.0)
```

#### 5.6.11 `tree`: `shipit help --tree`
```
shipit
├── deploy (d, ship)    Deploy a build to an environment
├── rollback            Roll an environment back to an earlier release
├── promote             Promote a release from one environment to another
├── status              Show what is running in each environment
├── logs                Stream or search service logs
├── env                 Manage environment variables for a service
│   ├── list (ls)       List variables for a service
│   ├── set             Set one or more variables
│   ├── unset (rm)      Remove variables
│   └── diff            Compare variables between environments
├── config              Read and write shipit settings
│   ├── get             Print a setting
│   └── set             Change a setting
└── version             Show version and build information
```

#### 5.6.12 `topic`: a generated topic, `shipit help environment`
```
ENVIRONMENT

   shipit reads these environment variables. A command-line flag wins over
   its variable, and the variable wins over the config file.

   SHIPIT_TIMEOUT          Give up after this many seconds    --timeout
   SHIPIT_STRATEGY         Default rollout strategy          deploy --strategy
   SHIPIT_HEALTH_TIMEOUT   Deploy health-check limit         deploy --health-timeout
   SHIPIT_TOKEN            API token                         deploy --token
   SHIPIT_HELP_THEME       Theme for help output             --help-theme
   SHIPIT_PAGER, PAGER     Pager for long help (default: less -FIRX)
   NO_COLOR, FORCE_COLOR   Turn color off or on
   COLUMNS                 Width for help output

SEE ALSO:
   shipit help config, shipit help global-options
```

**An authored topic:** `shipit help strategies`, with `Markup: MarkdownLite` rendering a pipe table.
```
STRATEGIES

   shipit can switch traffic three ways.

   Strategy     Extra capacity   Time to full traffic   Rollback speed
   rolling      none             slow                   slow
   blue-green   100%             instant                instant
   canary       small            staged                 fast

   Choose with 'shipit deploy --strategy NAME'.
```

#### 5.6.13 `topics`: `shipit help topics`
```
HELP TOPICS

   environment      Environment variables shipit reads
   exit-codes       What each exit code means
   global-options   Options every command accepts
   config           Settings in the config file, with their flags and variables
   strategies       How the deploy strategies differ
   themes           Help themes you can choose or write
   templates        Customizing help templates

Run 'shipit help <topic>' to read one.
```

#### 5.6.14 `search`: `shipit help --search rollback`
```
Help matching "rollback"

COMMANDS:
   rollback                 Roll an environment back to an earlier release
   deploy                   ...health checks fail, an automatic rollback...

OPTIONS:
   deploy --no-rollback     Leave a failed deploy in place for debugging

TOPICS:
   strategies               ...Rollback speed...
```

#### 5.6.15 `examples`: `shipit help deploy --examples`
```
EXAMPLES: shipit deploy

   # Deploy the newest build to staging
   $ shipit deploy staging

   # Send 25% of production traffic to a tagged build
   $ shipit deploy production v2.4.0 --strategy canary --canary-percent 25
   Rolling out v2.4.0 to production (canary 25%)... healthy in 2m14s

   # Preview a deploy without changing anything
   $ shipit deploy production --dry-run
```

#### 5.6.16 `unknown_command`: `shipit deplyo` (stderr, exit 1)
```
error: unknown command 'deplyo' for 'shipit'

Did you mean this?
   deploy    Deploy a build to an environment

Run 'shipit help' for a list of commands.
```

#### 5.6.17 `usage_error`: unknown flag and invalid value (stderr, exit 1)
```
error: unknown option '--stratgy' for 'shipit deploy'

   tip: a similar option exists: '--strategy'
   tip: to pass '--stratgy' as an argument, put it after '--'

USAGE:
   shipit deploy [options] <environment> [<build>]

Run 'shipit deploy --help' for more.
```
```
error: invalid value 'canery' for '--strategy'

   tip: did you mean 'canary'?
   choices: rolling, blue-green, canary

Run 'shipit help deploy --strategy' for more.
```

#### 5.6.18 `unknown_topic`: `shipit help stratgies` (stderr, exit 1)
```
error: no help topic or command named 'stratgies'

Did you mean this?
   strategies    How the deploy strategies differ

Run 'shipit help topics' for every topic.
```

#### 5.6.19 `deprecation`: `shipit push` (stderr, the command still runs)
```
warning: 'shipit push' is deprecated and will be removed in 3.0; use 'shipit upload'.
```

#### 5.6.20 `version`: `shipit --version`, then `shipit version`
```
shipit 2.4.0
```
```
shipit 2.4.0
   commit:    8714b50 (2026-11-18)
   built:     go1.27.3 darwin/arm64
   license:   MIT

Report bugs: https://shipit.example.com/issues
```

#### 5.6.21 `themes`: `shipit help --themes`
```
HELP THEMES (current: classic)

   classic          UPPERCASE: headings, color on a TTY
   modern           Bold UPPERCASE headings without colons
   boxed            Sections in rounded panels
   man              Man-page layout: NAME, SYNOPSIS, DESCRIPTION
   compact          Title-case headings, tight spacing
   plain            No color or emphasis; screen-reader friendly
   high-contrast    Bold and underline only, no hue
   solarized        (user, extends modern) themes/solarized.json
   team             (project, extends classic) .shipit/themes/team.json

Preview: shipit help deploy --help-theme modern
Set:     shipit config set help.theme modern
```

**The same `command_brief` page in three other themes**, to show that a theme changes only appearance:

`modern`:
```
Deploy a build to an environment

USAGE
  shipit deploy [options] <environment> [<build>]

OPTIONS
  -s --strategy <name>   Rollout strategy (rolling)
  -y --yes               Skip the confirmation prompt

EXAMPLE
  $ shipit deploy staging
```

`compact`:
```
Deploy a build to an environment

Usage: shipit deploy [options] <environment> [<build>]

Options:
  -s, --strategy <NAME>  Rollout strategy [default: rolling]
  -y, --yes              Skip the confirmation prompt

Example: shipit deploy staging
```

`boxed`:
```
 Usage: shipit deploy [options] <environment> [<build>]

 Deploy a build to an environment

╭─ Options ──────────────────────────────────────────────────╮
│ --strategy  -s  <name>  Rollout strategy [default: rolling] │
│ --yes       -y          Skip the confirmation prompt        │
╰────────────────────────────────────────────────────────────╯
```

#### 5.6.22 `man`: `shipit help --man deploy` (roff, shown through the pager)
```
.TH SHIPIT-DEPLOY 1 "2026-11-19" "shipit 2.4.0" "shipit manual"
.SH NAME
shipit-deploy \- Deploy a build to an environment
.SH SYNOPSIS
.B shipit deploy
[\fIoptions\fR] \fIenvironment\fR [\fIbuild\fR]
.SH DESCRIPTION
Deploy uploads a build and switches traffic to it using the chosen strategy.
.SH OPTIONS
.TP
.BR \-s ", " \-\-strategy " " \fINAME\fR
Rollout strategy: rolling, blue-green or canary. Default: rolling.
.SH EXIT STATUS
.TP
.B 4
Health checks failed; traffic was not switched.
.SH ENVIRONMENT
.TP
.B SHIPIT_STRATEGY
Default for \-\-strategy.
.SH EXAMPLES
.EX
shipit deploy production v2.4.0 \-\-strategy canary
.EE
.SH SEE ALSO
.BR shipit-rollback (1),
.BR shipit-status (1)
```

#### 5.6.23 `markdown`: `shipit help --export markdown docs/cli` writes `docs/cli/shipit_deploy.md`
````
# shipit deploy

Deploy a build to an environment

```
shipit deploy [options] <environment> [<build>]
```

Aliases: `shipit d`, `shipit ship`

## Options

| Flag | Default | Env | Description |
|---|---|---|---|
| `-s`, `--strategy NAME` | `rolling` | `SHIPIT_STRATEGY` | Rollout strategy: `rolling`, `blue-green`, `canary` |
| `-y`, `--yes` | | | Skip the confirmation prompt |

## Examples

```sh
shipit deploy staging
```

See also: [shipit rollback](shipit_rollback.md), [strategies](topic_strategies.md)
````

#### 5.6.24 JSON: `shipit help deploy --format json` (excerpt)
```json
{
  "path": ["shipit", "deploy"],
  "summary": "Deploy a build to an environment",
  "usage": "shipit deploy [options] <environment> [<build>]",
  "aliases": ["d", "ship"],
  "arguments": [{"name": "environment", "required": true}, {"name": "build", "default": "newest build of current branch"}],
  "flagGroups": [{"id": "rollout", "title": "Rollout", "flags": [
    {"name": "strategy", "short": "s", "placeholder": "NAME", "default": "rolling",
     "env": ["SHIPIT_STRATEGY"], "choices": [{"value": "rolling", "summary": "Replace instances in batches"}]}]}],
  "exitCodes": [{"code": 4, "meaning": "Health checks failed; traffic was not switched"}],
  "seeAlso": ["shipit rollback", "topic:strategies"]
}
```

### 5.7 Where each survey finding is covered

| Survey item | Covered by |
|---|---|
| §1.1 section order | `Sections.Root/Command/Group` (5.3.5) |
| §1.2 invocation forms | `Invocation` (5.3.1) |
| §1.3 POSIX/docopt usage notation | `_usage` partial, built from `ArgDef`/`FlagDef`; `Width.WrapUsage` |
| §1.4 two-column flags, long-only flags aligned | `_flag_row` partial; theme `indent`; `Width.NextLineAt` |
| §1.5 placeholders | `FlagDef.Placeholder`, back-quote rule, `Placeholders.Fallback` (5.3.3) |
| §1.6 inline defaults and choices | `Values` (5.3.2), theme marker text |
| §1.7 hidden and aliases | `Visibility`, `Aliases`, `Sections.Aliases` |
| §1.8 footer and docs URL | `Footer` (5.3.13), `CmdDocsURL` |
| §1.9 streams and exit codes | `Streams`, `ExitCodes` (5.3.1, 5.3.12) |
| §2.1 heading style | theme `text.headingCase/headingColon` (5.4) |
| §2.2 defaults, env, choices | `Values`, `FlagDef.Env/Choices/DefaultText/Sensitive/ConfigKey` |
| §2.3 placeholder vocabulary, booleans | `Placeholders.BoolStyle/Attach`, theme placeholder brackets |
| §2.4 global and inherited flags | `GlobalFlags` (5.3.4), `global_options` template |
| §2.5 command and flag grouping, plugins | `Groups`, `CmdGroup`, `FlagGroup`, `RowsProvider`, `PluginMarker` |
| §2.6 where Usage sits | `Sections.*` order |
| §2.7 short vs long help | `Levels`, `Summary`/`Description`/`Details`, the `*_brief` templates |
| §2.8 topics, categories, levels, per-component help | `Topics`, generated topics, `flag_group`, `flag`, `HelpFunc`, `Rows` |
| §2.9 customization mechanisms | `Replace`, `HelpFunc`/`HelpTemplate` per subtree, template lookup order, `Templates.Text` hooks, `--format json` |
| §2.10 color and theming | `Theme` (5.3.9), theme files (5.4), `NO_COLOR`/`FORCE_COLOR`, light/dark, downgrade |
| §2.11 wrapping and width | `Width` (5.3.10) |
| §2.12 pager | `Pager` (5.3.11) |
| §2.13 suggestions, usage on error, tips, exit codes | `Errors`, `ExitCodes` (5.3.12) |
| §2.14 man, Markdown, completion | `Docs` (5.3.14), `man`/`markdown` templates, JSON model |
| §3 curl curated subset | `Visibility: Essential`, `Levels.BriefLimit` |
| §3 ffmpeg help levels, per-component help | Brief/Standard/Full levels; `HelpFunc` on flags; `flag_group` |
| §3 kubectl skill-level groups, global options moved out | `CmdGroup` titles; `GlobalFlags.Subcommands: GlobalTopic` |
| §3 gh help topics, LEARN MORE, `$` examples, inherited flags | `Topics.InRoot`, `Footer`, theme `examplePrompt`, `GlobalFlags.Inherited` |
| §3 git task groups, concept guides, `-h`/`--help` split | groups with `SeeAlso`; topics; `Levels.ShortFlag: Brief` |
| §3 go additional help topics, terse `<cmd> -h` | `Topics`; `Levels` |
| §3 helm Markdown tables | `Markup: MarkdownLite` |
| §3 bun example arguments in the command table | `Example.Tags` lets a theme or template show a sample argument column |
| §3 zig build project-defined help | `RowsProvider` |
| §3 uv concise `-h`, paged long help, topical groups | `Levels`, `Pager.Levels`, `FlagGroup` |
| §3 Swift visibility levels, enum value help, SEE ALSO | `Visibility`, `Choices` with Summary, `SeeAlso` |
| §3 clap template tags, styles, flatten, help_expected, man/completion | templates and partials, theme roles, `all_commands`/`tree`, `LintHelp`, `Docs` |
| §3 ripgrep short and long templates, self-emitted man page | `*_brief` templates, `help --man`, `help --export man` |
| §3 cobra subtree inheritance, doc generation, SuggestFor | `HelpFunc`/`HelpTemplate` per subtree, `Docs`, `SuggestFor` |
| §3 fang full theming via help func | theme roles (5.4), `Replace` |
| §3 kong layout switches, interpolation, HelpProvider | themes and `Sections`, `Values` markers, `HelpFunc` |
| §3 ff help as data | `--format json`, `HelpModel` |
| §3 urfave categories for flags and commands, flag-line hooks | `FlagGroup`/`CmdGroup`, the `_flag_row` partial is overridable |
| §3 kingpin alternative templates, `--help-long` | built-in themes and templates, `Levels.AllSwitch` |
| §3 go-flags choice rendering, hidden defaults | `Choices: Inline`, `FlagDef.Sensitive` |
| §3 rich-click user-chosen themes, restyling | `--help-theme`, `SHIPIT_HELP_THEME`, user theme directory |
| §3 oclif help classes and topics | `Replace`, template overrides, `Topics` |
| §3 commander before/after hooks | `Templates.Text` (5.3.8) |
| §3 .NET `/?` | `Invocation.WindowsAliases` |
| §3 GNU bug-report footer | `Footer.BugsURL`, `version` template |
| §3 clig.dev examples first, concise help on missing args, per-command docs links, pager on a TTY only | `Sections` order, `missing_args`, `CmdDocsURL`, `Pager.Mode: Auto` |

**Additions that no surveyed tool has, all listed in 5.3 and 5.6:**
- templates written to disk for users to read and edit (`help --export-templates`);
- help for one flag (`help <cmd> --<flag>`, with an optional `HelpFunc`);
- JSON output of any help page;
- generated `config` and `templates` topics.

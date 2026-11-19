# Survey: how CLIs and CLI libraries shape help

This survey reports what exists and makes no recommendation. It draws on three sources, gathered on 2026-11-19:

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

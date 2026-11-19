# Synthesis: how go-cliutil's help system should work

Brainstorm with Mike, 2026-11-19. The reference design is E-2654's outcome, section 5. The E-2541 plan's fifteen option tables were advisory only, and this synthesis replaces them. Where the two disagree, this synthesis wins.

## 1. Goal and scope

- go-cliutil aims to have the most feature-rich help of any Go CLI library. E-2654 section 5 is the picture of "adequate".
- **The focus now is the data model and the core architecture**, and the aim is a core that is feature complete: adding any of the later features must not need a breaking change.
- Add-on features come later, each as its own task. They are man pages, Markdown, JSON output, search, tree view, the pager, shell completion and did-you-mean suggestions.
- go-cliutil is pre-v1.0, so the template data model and the functions templates can call are public API with no compatibility promise yet.

## 2. Themes are template sets

This changes the earlier settlement (2026-11-19, in E-2654), under which a theme was one JSON file of styles.

- **A theme is a directory of `text/template` files plus a manifest**, not a JSON style file alone. The manifest holds the theme's name, `extends`, the template data-model version it targets, and its color and role styles.
- **Child themes, as in WordPress.** A theme that names a parent in `extends` overrides only the templates it needs and inherits the rest. The chain ends at go-cliutil's `classic`.
- **Who writes themes:**
  - go-cliutil ships built-in themes that work with every go-cliutil app.
  - An app developer writes themes, or embeds a third party's. For example, Larry embeds Joe's theme from `github.com/devjoe/joes-theme` into shipit.
  - End users install themes others distribute. Mike expects nearly everyone who changes help to be a theme author distributing a theme, and almost no one to customize help just for themselves.
- **A theme is specific to an app when it uses that app's additions.** A theme that calls shipit's `DeliveryAddress` is a shipit theme. Themes live per app, so nothing more is needed. There is no shared cross-app theme directory: Mike doesn't expect users to have more than one go-cliutil app, and will revisit if that changes.
- **go-cliutil manages themes, so apps write no theme code.** It handles discovery, installation, selection, `extends` resolution, listing, export and validation.
- **Themes live on disk where users can read them.** go-cliutil installs the built-in themes and the app's embedded themes into the `themes/<name>/` directory under the app's user config directory. It owns those installed copies and overwrites them when their version changes. A user or third party who wants changes writes a child theme, which an upgrade of its parent leaves alone, while the parent keeps getting fixes. Exporting a theme exposes no more API than installing it does.
- **The manifest declares a data-model version.** A theme whose version doesn't match is skipped with a warning, and help falls back to `classic`. A template that fails at run time also falls back to the built-in template.
- **Themes carry no Go code.** `text/template`'s branches and loops are enough, provided go-cliutil gives templates a rich object model and enough convenience methods.

## 3. The template object model

- Templates call **convenience methods on a view model built for templates**, not general helper functions. The methods are nil-safe, return values ready to print, never return errors, and take few arguments. For example, `{{range .Flags.Visible}}{{.Names}} {{.Markers}}` instead of template code that builds those strings itself.
- **Apps can extend and override what templates see:**
  - an app can override what a template function or method returns;
  - extra template data, both app-wide and for each command, so an app theme can show fields go-cliutil doesn't know about;
  - labels and messages ("USAGE", "Did you mean") come from a table the app can override instead of being written into templates, which keeps localization possible later without a breaking change;
  - per-section providers, which replace one section's data without replacing its template.
- **Charm's lipgloss sits behind an interface.** go-cliutil has a small default implementation. lipgloss is an adapter in a nested module, so apps that don't opt in never pull in Charm's dependencies. The interface covers span styling, terminal capabilities (color depth, light or dark background) and ANSI-aware width. Layout and panels stay in templates.

## 4. What the core architecture must support now, for later add-ons

| Later add-on | What the core needs now |
|---|---|
| Pager, search | The renderer writes to a buffer, not straight to the stream |
| Tree, search, `help --all` | The template context exposes the whole command tree, not just the current command |
| Shell completion | Flags and arguments can supply values at run time, declared when they are registered |
| Did-you-mean, usage errors | Error output goes through the help renderer and the theme |
| Man pages, Markdown | Handled as themes (template sets with color off), not as a separate format |
| JSON output | The help model is plain data that can be serialized, with no function-valued fields |
| Help levels, topics | Visibility on every item, and help topics that aren't commands, are in the model from the start |

## 5. Invocation

- **`-h`, `--help` and `help` all show the same page.** The split some tools make (clap, git) has no reason here.
- **`<cmd> --help` always shows help for the command**, whatever else is on the line. People take a command from shell history and add `--help` to the end, and they want help on the command.
- **Help for one flag (ROADMAP item 3):**
  - `app help <cmd> --<flag> [--<flag>...]`. Everything after `help` names what to show help for and is never parsed as a flag.
  - `app <cmd> --help=<flag>` (dashes optional). `--help` takes an optional value, written only in the `=` form.
  - **`flaghelp`, an alias of `help`**, so people who scan the command list can find it. The app can turn it off.
  - A short, labeled hint in each command's flags section, such as `FLAG HELP: shipit deploy --help=--strategy`. It comes from the theme. Mike's reason, after Nielsen: people scan, they don't read, so a sentence-long hint gets missed.
- `-h` and `--help` always mean help, unless they come after `--` or are a flag's value written with `=`.

## 6. Help when config is broken

- Help loads config **best effort**. If config fails to load, help falls back to the `classic` theme and prints a one-line warning that says how to fix it. There is no separate `THEME` fallback file.
- The cause is broader than help: `CmdRunner` makes loading config a precondition for every command. Having each command declare what it needs from config (required, best effort or none) covers help, version and a future doctor command. That work has its own follow-up task.
- Help settings stay a `help` property in the app's config. Only the theme's name goes there, never the theme itself.

## 7. Exit codes

- Usage errors exit with **2**, matching the Go `flag` package, clap and POSIX tools. Config load errors, which use 2 today, need a new number.
- The mapping from error class to exit code is an app-level table, and go-cliutil supplies the defaults. This matters for agents: Claude Code hooks, which Endless uses, treat 2 as a blocking error.

## 8. Agent mode (spun out)

Agent awareness is wider than help, and other agents besides Claude (ChatGPT, Gemini, Grok, and so on) may need it. Examples:

- detection from markers such as `CLAUDECODE` and `CLAUDE_CODE_ENTRYPOINT`;
- more compact output;
- headers and footers that are opt-in for output an agent is likely to pipe to `head` or `tail`.

For help, agent mode would just select a built-in `agent` theme: plain, with no pager and no color. Agent mode has its own brainstorm task.

## 9. Field names

- Commands gain `Summary`, the one line shown in command lists. When `Summary` is empty, help uses the first line of `Description`.
- With that fallback, existing apps render as they do today, and `Description` is free to hold paragraphs. No `Details` field on commands is needed.

## 10. Taken from E-2654 section 5 without dispute

E-2654 section 5 stands as the reference except where this synthesis differs. It covers:

- the registration-data additions (visibility levels, groups, topics, choices with their own summaries, env vars, deprecation, examples by level);
- help levels (Brief, Standard and Full) and the `--all` switch;
- streams: help that was asked for goes to stdout and exits 0, and errors go to stderr;
- the color rules: color off when not on a TTY or when `NO_COLOR` is set, and `FORCE_COLOR` turns it on;
- the template list and partials, recast as the contents of a theme.

Section 5's JSON theme format survives as the style part of a theme's manifest.

## Follow-ups

- **Build go-cliutil's help core**, under E-2653: the data model, the template view model and the theme engine, planned from this synthesis.
- **A brainstorm on agent mode for go-cliutil.**
- **Commands declare what they need from config**, so help, version and doctor run when config is broken.
- **Usage errors move to exit code 2**, plus an app-level exit-code table.
- **The add-ons in section 4** each get their own task after the core lands. This is post-land item P1 on E-2666.
- **Decisions (accepted):** ED-1675, themes are template sets with child-theme inheritance; ED-1676, usage errors exit with code 2.

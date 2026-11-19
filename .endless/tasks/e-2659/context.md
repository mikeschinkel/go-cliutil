Raised by Mike on 2026-11-19 after E-2648 landed, while discussing that a broken config file blocks an app's help. When a config file is corrupt, the user needs a way to correct it, and go-cliutil should supply that out of the box so each app does not implement it. go-cliutil has no config or doctor command today.

Mike's starting ideas, input to the discussion rather than decisions:
- A doctor command shipped by go-cliutil, so an app adds subcommands or checks instead of building doctor from scratch; doctor config would be the first. Open: whether doctor takes subcommands at all, and whether to wait until endless and gomion have proper doctor commands.
- An app that wants config reset registers its own command that calls the same function; Mike considers that as good as an alias and in some ways better.
- When a config load fails, the app offers the recovery command by default, with an option to run it automatically.

What the command can do depends on go-cfgstore's detection and repair, decided in the go-cfgstore brainstorm that blocks this one. The help brainstorm separately requires that help work when config fails, and its error could point at this command.
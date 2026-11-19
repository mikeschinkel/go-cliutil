Raised by Mike in gomion E-2534 on 2026-11-01 while discussing go-cliutil's handler inputs: the help system today is very inadequate and probably needs a full brainstorm of its own. Related facts from that discussion: the help command is the only consumer that needs the raw command line, and CmdRunner.RunCmd special-cases it by stripping its own name from the slice. go-cliutil ROADMAP item 3 (flag-specific help functions) is in scope.

Mike stated these starting requirements on 2026-11-18 while planning the go-cliutil handler rebuild. They are input to the discussion, not settled decisions.

- go-cliutil includes a fully fleshed-out default help, driven by the information registered about each command.
- An app can replace help entirely with its own custom help.
- Help renders from one or more text/template files embedded in the Go app and written to disk, so a user can learn from them and customize them.
- Helper methods carry complex expressions, so templates hold only simple loops and branches.
- Help supports named themes. A user can choose a preferred theme and write their own.
- Themes might later extend to how other output is displayed, but that is outside help's scope.

Today each app writes its own help command, and go-cliutil supplies only ShowMainHelp, ShowCmdHelp and two embedded templates. ROADMAP item 3 (flag-specific help functions) is also in scope.

Found while building E-2648 (2026-11-18), added at Mike's direction on 2026-11-19: CmdRunner calls the app's ConfigFunc before every command, help included. When an app's config file is broken, `myapp help` fails with the config error, so a user cannot get help to fix the config. The brainstorm decides how help dispatch avoids this, for example by skipping ConfigFunc for help or by letting help run when config fails.

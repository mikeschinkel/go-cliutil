Filed from gomion's planning of RunCLIArgs (the RunCLI signature change), 2026-11-24, at Mike's request.

How it works today: cliutil.Writer (writer.go) has Printf, Errorf, Loud, V2, V3, Writer and ErrWriter, and no way to read or change quiet or verbosity once built; cliutil.NewWriter fixes both from WriterArgs. cliWriter caches the Writers V2(), V3() and Loud() return, each holding its own copy of the settings. WriterLogger (writer_logger.go) also implements the interface.

What prompted it: gomion's RunCLI will accept a Writer supplied from outside (for tests, go-testutil's BufferedWriter) and must apply the -q and -v flags it parses to that Writer. Mike chose, 2026-11-24, methods that return a new Writer over the same streams rather than mutating setters, because a setter would leave the cached V2/V3/Loud Writers with stale settings.

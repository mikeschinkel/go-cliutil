Planned from the E-2628 session, 2026-11-26.

**Why With methods, not setters.** Mike chose, 2026-11-24, methods returning a new Writer over mutating setters: cliWriter caches the Writers V2(), V3() and Loud() return, each with its own copy of the settings, so a setter would leave them stale.

**Why this exists.** gomion's RunCLI will take a Writer from outside (for tests, go-testutil's BufferedWriter), and go-cfgstore's CreateWriterLogger (E-2672) applies provided Quiet and Verbosity to it with these methods.

**Found while planning.** V2() and V3() drop quiet, so -q never silenced -v output; fixed here because WithQuiet has to define what the derived Writers do anyway. NewWriter panics on verbosity 0 although ParseVerbosity and the --verbosity validation accept it, so --verbosity 0 should pass validation and then panic (read from the code, not run).

**Not an implementer.** WriterLogger's V2() and V3() return WriterLogger, not Writer, so it does not satisfy cliutil.Writer; it gets the new methods for symmetry with its V2/V3.

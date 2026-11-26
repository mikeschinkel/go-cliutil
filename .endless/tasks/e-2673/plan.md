**Interface.** cliutil.Writer gains:

```go
Quiet() bool
Verbosity() Verbosity
WithQuiet(quiet bool) Writer
WithVerbosity(v Verbosity) Writer
```

**cliWriter.** The getters return the Writer's settings. WithQuiet and WithVerbosity return a new *cliWriter over the same StdIO with one setting changed, the same useLevel, and empty V2/V3/Loud caches, so no cached Writer carries stale settings; the receiver is unchanged. cliWriter gains a `loud bool` that Loud() sets: a loud Writer prints whatever its quiet setting, so WithQuiet(true) on it changes what Quiet() reports but not what it prints.

**Quiet reaches V2 and V3.** Today V2() and V3() build their Writers without copying quiet, so `-q` does not silence `-v` output. They copy it.

**Verbosity 0.** NewWriter and WithVerbosity accept 0..3 (Mike, 2026-11-25: 0 stays a real level, cliutil.NoVerbosity: Printf writes nothing), and panic outside it as NewWriter does today. The --verbosity flag's usage text says "0 to 3, default 1".

**WriterLogger.** It embeds Writer, so it gets Quiet() and Verbosity() by promotion. It gains WithQuiet and WithVerbosity returning a WriterLogger that keeps its Logger, as its V2() and V3() already do.

**Order.** go-cliutil's test/ module uses go-testutil's BufferedWriter as a cliutil.Writer (buffered_writer_test.go, and EchoKey in terminal_test.go). Those tests compile only against a go-testutil release whose BufferedWriter has the four methods, so E-2674 lands and is tagged first, and this task bumps test/go.mod to that tag.

**Release.** Adding methods to an interface breaks its other implementers, so after landing this task tags v0.7.0 (v0.6.0 is current).

**Tests** in test/writer_test.go: getters; WithQuiet and WithVerbosity leave the receiver unchanged and give a Writer whose Printf obeys the new setting; V2/V3 of a quiet Writer print nothing; a Loud Writer prints after WithQuiet(true); verbosity 0 from NewWriter and from WithVerbosity prints nothing from Printf and still prints Errorf; WithVerbosity(4) panics; WriterLogger.WithQuiet keeps its Logger.

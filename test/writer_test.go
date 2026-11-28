package test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-testutil"
)

// TestNewWriter_WritesToStdIO proves that every writer NewWriter derives
// writes to the dt.StdIO given in WriterArgs.IO, not to the process streams.
func TestNewWriter_WritesToStdIO(t *testing.T) {
	var out, errOut bytes.Buffer
	w := cliutil.NewWriter(&cliutil.WriterArgs{
		IO:        dt.NewStdIO(&out, &errOut),
		Verbosity: 3,
	})

	if w.Writer() != &out {
		t.Errorf("Writer() should be the StdIO's Output(), got %T", w.Writer())
	}
	if w.ErrWriter() != &errOut {
		t.Errorf("ErrWriter() should be the StdIO's ErrOut(), got %T", w.ErrWriter())
	}

	w.Printf("base\n")
	w.V2().Printf("v2\n")
	w.V3().Printf("v3\n")
	w.Loud().Printf("loud\n")
	w.V2().Loud().Printf("v2-loud\n")

	w.Errorf("err: %v\n", errors.New("line 1\nline 2"))
	w.V2().Errorf("v2-err\n")
	w.V3().Errorf("v3-err\n")
	w.Loud().Errorf("loud-err\n")
	w.V3().Loud().Errorf("v3-loud-err\n")

	wantOut := "base\nv2\nv3\nloud\nv2-loud\n"
	if got := out.String(); got != wantOut {
		t.Errorf("stdout: want %q, got %q", wantOut, got)
	}
	wantErr := "err: line 1; line 2\nv2-err\nv3-err\nloud-err\nv3-loud-err\n"
	if got := errOut.String(); got != wantErr {
		t.Errorf("stderr: want %q, got %q", wantErr, got)
	}
}

// TestNewWriter_VerbosityAgainstStdIO proves the verbosity gate still applies
// to the V2 and V3 writers when they write to a StdIO.
func TestNewWriter_VerbosityAgainstStdIO(t *testing.T) {
	var out, errOut bytes.Buffer
	w := cliutil.NewWriter(&cliutil.WriterArgs{
		IO:        dt.NewStdIO(&out, &errOut),
		Verbosity: 2,
	})

	w.Printf("base\n")
	w.V2().Printf("v2\n")
	w.V3().Printf("v3\n")

	want := "base\nv2\n"
	if got := out.String(); got != want {
		t.Errorf("stdout at verbosity 2: want %q, got %q", want, got)
	}
}

// TestNewWriter_QuietAgainstStdIO proves Quiet silences Printf but not
// Errorf or Loud() when writing to a StdIO.
func TestNewWriter_QuietAgainstStdIO(t *testing.T) {
	var out, errOut bytes.Buffer
	w := cliutil.NewWriter(&cliutil.WriterArgs{
		IO:        dt.NewStdIO(&out, &errOut),
		Quiet:     true,
		Verbosity: 1,
	})

	w.Printf("quiet\n")
	w.Loud().Printf("loud\n")
	w.Errorf("err\n")

	if got := out.String(); got != "loud\n" {
		t.Errorf("stdout when quiet: want %q, got %q", "loud\n", got)
	}
	if got := errOut.String(); got != "err\n" {
		t.Errorf("stderr when quiet: want %q, got %q", "err\n", got)
	}
}

// TestNewWriter_NilIODefaultsToProcessStreams proves a caller passing
// WriterArgs without IO keeps the process streams, and that no derived
// writer dereferences a nil StdIO. Printf("") writes zero bytes, which still
// calls Write on the underlying writer, so a nil one would panic here.
func TestNewWriter_NilIODefaultsToProcessStreams(t *testing.T) {
	w := cliutil.NewWriter(&cliutil.WriterArgs{Verbosity: 3})

	if w.Writer() == nil {
		t.Fatal("Writer() should not be nil when WriterArgs.IO is nil")
	}
	if w.ErrWriter() == nil {
		t.Fatal("ErrWriter() should not be nil when WriterArgs.IO is nil")
	}

	w.Printf("")
	w.V2().Printf("")
	w.V3().Printf("")
	w.Loud().Printf("")
	w.V2().Loud().Printf("")
	w.V3().Loud().Printf("")
	w.Loud().V2().Printf("")
	w.Errorf("")
	w.V2().Errorf("")
	w.V3().Errorf("")
	w.Loud().Errorf("")
}

// TestNewWriter_NilArgsDefaultsToProcessStreams proves NewWriter(nil) keeps
// working as it did before WriterArgs gained IO.
func TestNewWriter_NilArgsDefaultsToProcessStreams(t *testing.T) {
	w := cliutil.NewWriter(nil)

	if w.Writer() == nil {
		t.Fatal("Writer() should not be nil for NewWriter(nil)")
	}
	w.Printf("")
	w.V2().Printf("")
	w.V3().Printf("")
	w.Loud().Printf("")
	w.Errorf("")
}

func newBufWriter(args cliutil.WriterArgs) (w cliutil.Writer, out, errOut *bytes.Buffer) {
	out, errOut = &bytes.Buffer{}, &bytes.Buffer{}
	args.IO = dt.NewStdIO(out, errOut)
	return cliutil.NewWriter(&args), out, errOut
}

// TestWriter_Getters proves Quiet and Verbosity report what NewWriter was given.
func TestWriter_Getters(t *testing.T) {
	w, _, _ := newBufWriter(cliutil.WriterArgs{Quiet: true, Verbosity: 2})
	if !w.Quiet() {
		t.Error("Quiet(): want true")
	}
	if w.Verbosity() != 2 {
		t.Errorf("Verbosity(): want 2, got %d", w.Verbosity())
	}
}

// TestWriter_WithQuiet proves WithQuiet gives a Writer over the same streams
// whose Printf obeys the new setting, and leaves the receiver unchanged.
func TestWriter_WithQuiet(t *testing.T) {
	w, out, _ := newBufWriter(cliutil.WriterArgs{Verbosity: 2})
	w.V2() // populate the receiver's cache before deriving
	q := w.WithQuiet(true)

	if w.Quiet() {
		t.Error("receiver Quiet(): want false after WithQuiet(true)")
	}
	if !q.Quiet() || q.Verbosity() != 2 {
		t.Errorf("derived: want quiet=true verbosity=2, got %v %d", q.Quiet(), q.Verbosity())
	}
	if q.Writer() != w.Writer() || q.ErrWriter() != w.ErrWriter() {
		t.Error("derived Writer should share the receiver's streams")
	}

	q.Printf("q\n")
	q.V2().Printf("q-v2\n")
	w.Printf("w\n")
	w.V2().Printf("w-v2\n")
	q.WithQuiet(false).Printf("unquiet\n")

	if want, got := "w\nw-v2\nunquiet\n", out.String(); got != want {
		t.Errorf("stdout: want %q, got %q", want, got)
	}
}

// TestWriter_WithVerbosity proves WithVerbosity gives a Writer whose Printf
// and V2/V3 obey the new level, and leaves the receiver unchanged.
func TestWriter_WithVerbosity(t *testing.T) {
	w, out, _ := newBufWriter(cliutil.WriterArgs{Verbosity: 1})
	w.V3() // populate the receiver's cache before deriving
	v := w.WithVerbosity(3)

	if w.Verbosity() != 1 {
		t.Errorf("receiver Verbosity(): want 1, got %d", w.Verbosity())
	}
	if v.Verbosity() != 3 {
		t.Errorf("derived Verbosity(): want 3, got %d", v.Verbosity())
	}

	w.V3().Printf("w-v3\n")
	v.V3().Printf("v-v3\n")
	v.V2().Printf("v-v2\n")
	// A V2 Writer keeps its use level through WithVerbosity.
	w.V2().WithVerbosity(1).Printf("v2-at-1\n")
	w.V2().WithVerbosity(2).Printf("v2-at-2\n")

	if want, got := "v-v3\nv-v2\nv2-at-2\n", out.String(); got != want {
		t.Errorf("stdout: want %q, got %q", want, got)
	}
}

// TestWriter_QuietReachesV2AndV3 proves a quiet Writer's V2 and V3 print
// nothing, however verbose.
func TestWriter_QuietReachesV2AndV3(t *testing.T) {
	w, out, errOut := newBufWriter(cliutil.WriterArgs{Quiet: true, Verbosity: 3})
	w.V2().Printf("v2\n")
	w.V3().Printf("v3\n")
	w.V2().Errorf("v2-err\n")

	if got := out.String(); got != "" {
		t.Errorf("stdout: want nothing, got %q", got)
	}
	if got := errOut.String(); got != "v2-err\n" {
		t.Errorf("stderr: want %q, got %q", "v2-err\n", got)
	}
	if !w.V2().Quiet() || !w.V3().Quiet() {
		t.Error("V2() and V3() should report the parent's quiet setting")
	}
}

// TestWriter_LoudIgnoresWithQuiet proves a Loud Writer prints after
// WithQuiet(true), which changes only what Quiet() reports.
func TestWriter_LoudIgnoresWithQuiet(t *testing.T) {
	w, out, _ := newBufWriter(cliutil.WriterArgs{Verbosity: 1})
	l := w.Loud().WithQuiet(true)
	l.Printf("loud\n")
	w.WithQuiet(true).Loud().Printf("quiet-then-loud\n")

	if !l.Quiet() {
		t.Error("Loud().WithQuiet(true).Quiet(): want true")
	}
	if want, got := "loud\nquiet-then-loud\n", out.String(); got != want {
		t.Errorf("stdout: want %q, got %q", want, got)
	}
}

// TestWriter_VerbosityZero proves verbosity 0 from NewWriter and from
// WithVerbosity writes nothing from Printf and still writes Errorf.
func TestWriter_VerbosityZero(t *testing.T) {
	w, out, errOut := newBufWriter(cliutil.WriterArgs{Verbosity: cliutil.NoVerbosity})
	w.Printf("new\n")
	w.Errorf("new-err\n")

	w2, out2, errOut2 := newBufWriter(cliutil.WriterArgs{Verbosity: 3})
	z := w2.WithVerbosity(0)
	z.Printf("with\n")
	z.V2().Printf("with-v2\n")
	z.Errorf("with-err\n")

	if out.String() != "" || out2.String() != "" {
		t.Errorf("stdout at verbosity 0: want nothing, got %q and %q", out.String(), out2.String())
	}
	if errOut.String() != "new-err\n" || errOut2.String() != "with-err\n" {
		t.Errorf("stderr at verbosity 0: got %q and %q", errOut.String(), errOut2.String())
	}
}

// TestWriter_VerbosityOutOfRangePanics proves NewWriter and WithVerbosity
// panic outside 0 to 3.
func TestWriter_VerbosityOutOfRangePanics(t *testing.T) {
	w, _, _ := newBufWriter(cliutil.WriterArgs{Verbosity: 1})
	mustPanic(t, func() { w.WithVerbosity(4) })
	mustPanic(t, func() { w.WithVerbosity(-1) })
	mustPanic(t, func() { cliutil.NewWriter(&cliutil.WriterArgs{Verbosity: 4}) })
	mustPanic(t, func() { cliutil.NewWriter(&cliutil.WriterArgs{Verbosity: -1}) })
}

// TestWriterLogger_WithMethodsKeepLogger proves WriterLogger's WithQuiet and
// WithVerbosity keep its Logger and change its Writer.
func TestWriterLogger_WithMethodsKeepLogger(t *testing.T) {
	w, out, _ := newBufWriter(cliutil.WriterArgs{Verbosity: 1})
	logger := testutil.NewNullLogger()
	wl := cliutil.NewWriterLogger(w, logger)

	q := wl.WithQuiet(true)
	v := wl.WithVerbosity(3)

	if q.Logger != logger || v.Logger != logger {
		t.Error("With methods should keep the WriterLogger's Logger")
	}
	if wl.Quiet() || !q.Quiet() {
		t.Errorf("Quiet(): want receiver false, derived true; got %v %v", wl.Quiet(), q.Quiet())
	}
	if wl.Verbosity() != 1 || v.Verbosity() != 3 {
		t.Errorf("Verbosity(): want receiver 1, derived 3; got %d %d", wl.Verbosity(), v.Verbosity())
	}
	q.Printf("quiet\n")
	v.V3().Printf("v3\n")
	if want, got := "v3\n", out.String(); got != want {
		t.Errorf("stdout: want %q, got %q", want, got)
	}
}

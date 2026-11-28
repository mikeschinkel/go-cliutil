// Package cliutil provides output management and synchronized writing for CLI applications.
package cliutil

import (
	"fmt"
	"io"
	"strings"
	"sync"

	"github.com/mikeschinkel/go-dt"
)

// Writer defines the interface for user-facing writer
type Writer interface {
	Printf(string, ...any)
	Errorf(string, ...any)
	Loud() Writer
	V2() Writer
	V3() Writer
	Writer() io.Writer
	ErrWriter() io.Writer

	// Quiet reports whether Printf output is suppressed.
	Quiet() bool

	// Verbosity reports the verbosity level Printf output is filtered by.
	Verbosity() Verbosity

	// WithQuiet returns a Writer over the same streams with the quiet setting
	// changed, leaving the receiver unchanged.
	WithQuiet(quiet bool) Writer

	// WithVerbosity returns a Writer over the same streams with the verbosity
	// changed, leaving the receiver unchanged. It accepts 0 (NoVerbosity,
	// where Printf writes nothing) to 3, and panics outside that range.
	WithVerbosity(v Verbosity) Writer
}

var _ Writer = (*cliWriter)(nil)

// cliWriter writes to a dt.StdIO for normal CLI usage. The Writers V2(), V3()
// and Loud() return are cached, each with its own copy of the settings, which
// is why settings change only through WithQuiet and WithVerbosity, never in
// place.
type cliWriter struct {
	io        dt.StdIO
	writer    io.Writer
	errWriter io.Writer
	quiet     bool
	// loud makes Printf ignore quiet; Loud() sets it.
	loud      bool
	loudW     Writer
	v2        Writer
	v3        Writer
	useLevel  int
	verbosity Verbosity
}

func (w *cliWriter) Writer() io.Writer {
	return w.writer
}

func (w *cliWriter) ErrWriter() io.Writer {
	return w.errWriter
}

func (w *cliWriter) Quiet() bool {
	return w.quiet
}

func (w *cliWriter) Verbosity() Verbosity {
	return w.verbosity
}

func (w *cliWriter) WithQuiet(quiet bool) Writer {
	cw := w.derive(w.useLevel)
	cw.quiet = quiet
	return cw
}

func (w *cliWriter) WithVerbosity(v Verbosity) Writer {
	mustBeValidVerbosity(v)
	cw := w.derive(w.useLevel)
	cw.verbosity = v
	return cw
}

// derive returns a new cliWriter over w's streams with w's settings, the
// given use level and empty V2/V3/Loud caches.
func (w *cliWriter) derive(useLevel int) *cliWriter {
	return &cliWriter{
		io:        w.io,
		writer:    w.io.Output(),
		errWriter: w.io.ErrOut(),
		quiet:     w.quiet,
		loud:      w.loud,
		verbosity: w.verbosity,
		useLevel:  useLevel,
	}
}

func (w *cliWriter) V2() Writer {
	if w.v2 == nil {
		w.v2 = w.derive(2)
	}
	return w.v2
}

func (w *cliWriter) V3() Writer {
	if w.v3 == nil {
		w.v3 = w.derive(3)
	}
	return w.v3
}

// Loud returns a Writer whose Printf prints whatever its quiet setting and
// verbosity.
func (w *cliWriter) Loud() Writer {
	var cw *cliWriter
	if w.loudW != nil {
		goto end
	}
	cw = w.derive(0)
	cw.loud = true
	w.loudW = cw
end:
	return w.loudW
}

// WriterArgs configures the Writer NewWriter returns.
type WriterArgs struct {
	// IO supplies the streams the Writer and every Writer it derives (V2, V3,
	// Loud) write to. Nil means the process streams, dt.NewDefaultStdIO().
	IO    dt.StdIO
	Quiet bool
	// Verbosity is 0 (NoVerbosity, where Printf writes nothing) to 3.
	Verbosity Verbosity
}

// NewWriter creates a console writer. It panics when args.Verbosity is
// outside 0 to 3.
//
//goland:noinspection GoUnusedExportedFunction
func NewWriter(args *WriterArgs) Writer {
	if args == nil {
		args = &WriterArgs{Verbosity: LowVerbosity}
	}
	if args.IO == nil {
		args.IO = dt.NewDefaultStdIO()
	}
	mustBeValidVerbosity(args.Verbosity)
	return &cliWriter{
		io:        args.IO,
		writer:    args.IO.Output(),
		errWriter: args.IO.ErrOut(),
		quiet:     args.Quiet,
		verbosity: args.Verbosity,
		useLevel:  1,
	}
}

func mustBeValidVerbosity(v Verbosity) {
	if v < NoVerbosity || HighVerbosity < v {
		panic(fmt.Sprintf("Invalid verbosity for cliutil.Writer; must be between 0-3; got %d", v))
	}
}

// Printf writes formatted writer to stdout
func (w *cliWriter) Printf(format string, args ...any) {
	if w.quiet && !w.loud {
		goto end
	}
	if int(w.verbosity) < w.useLevel {
		goto end
	}
	_, _ = fmt.Fprintf(w.writer, format, args...)
end:
	return
}

// Errorf writes formatted error writer to doterr
func (w *cliWriter) Errorf(format string, args ...any) {
	for i, arg := range args {
		err, ok := arg.(error)
		if !ok {
			continue
		}
		// Replace newlines in errors with semicolons
		args[i] = shortenHomeDir(strings.ReplaceAll(err.Error(), "\n", "; "))
	}
	_, _ = fmt.Fprintf(w.errWriter, format, args...)
}

// homeDir is the user's home directory as Initialize found it. Errorf reads
// this copy rather than dt.GetUserHomeDir(), which panics before
// dt.EnsureUserHomeDir() runs, so printing an error can never panic. Before
// Initialize runs it is empty and Errorf prints paths in full.
var (
	homeDir   dt.DirPath
	homeDirMu sync.RWMutex
)

func setHomeDir(dir dt.DirPath) {
	homeDirMu.Lock()
	defer homeDirMu.Unlock()
	homeDir = dir
}

// shortenHomeDir replaces every "<home>/" in s with "~/". Matching the
// trailing slash keeps a sibling such as "/home/ab" from being shortened when
// the home directory is "/home/a".
func shortenHomeDir(s string) string {
	homeDirMu.RLock()
	dir := homeDir
	homeDirMu.RUnlock()
	if dir != "" {
		s = strings.ReplaceAll(s, string(dir)+"/", "~/")
	}
	return s
}

package iostreams

import (
	"bytes"
	"io"
	"os"

	"github.com/mattn/go-isatty"
)

// IOStreams abstracts stdin/stdout/stderr for testability.
type IOStreams struct {
	In     io.ReadCloser
	Out    io.Writer
	ErrOut io.Writer

	isStdinTTY  bool
	isStdoutTTY bool
}

// System returns an IOStreams configured with the real OS streams
// and auto-detected TTY status.
func System() *IOStreams {
	return &IOStreams{
		In:          os.Stdin,
		Out:         os.Stdout,
		ErrOut:      os.Stderr,
		isStdinTTY:  isatty.IsTerminal(os.Stdin.Fd()),
		isStdoutTTY: isatty.IsTerminal(os.Stdout.Fd()),
	}
}

// Test returns an IOStreams backed by in-memory buffers for use in tests.
// All TTY flags default to false.
func Test() (ios *IOStreams, stdin *bytes.Buffer, stdout *bytes.Buffer, stderr *bytes.Buffer) {
	stdin = &bytes.Buffer{}
	stdout = &bytes.Buffer{}
	stderr = &bytes.Buffer{}

	ios = &IOStreams{
		In:     io.NopCloser(stdin),
		Out:    stdout,
		ErrOut: stderr,
	}
	return
}

func (s *IOStreams) IsStdinTTY() bool  { return s.isStdinTTY }
func (s *IOStreams) IsStdoutTTY() bool { return s.isStdoutTTY }
func (s *IOStreams) SetStdinTTY(v bool)  { s.isStdinTTY = v }
func (s *IOStreams) SetStdoutTTY(v bool) { s.isStdoutTTY = v }

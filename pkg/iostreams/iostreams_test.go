package iostreams

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTest_ReturnsWorkingBuffers(t *testing.T) {
	ios, stdin, stdout, stderr := Test()

	assert.NotNil(t, ios)
	assert.NotNil(t, stdin)
	assert.NotNil(t, stdout)
	assert.NotNil(t, stderr)

	// Write to stdin and read through ios.In
	stdin.WriteString("hello")
	buf := make([]byte, 5)
	n, err := ios.In.Read(buf)
	assert.NoError(t, err)
	assert.Equal(t, 5, n)
	assert.Equal(t, "hello", string(buf))
}

func TestTest_WritesToBuffers(t *testing.T) {
	tests := []struct {
		name   string
		write  func(*IOStreams)
		check  func(*testing.T, string, string)
	}{
		{
			name: "Out writes to stdout buffer",
			write: func(ios *IOStreams) {
				ios.Out.Write([]byte("out-data"))
			},
			check: func(t *testing.T, stdout, stderr string) {
				assert.Equal(t, "out-data", stdout)
				assert.Empty(t, stderr)
			},
		},
		{
			name: "ErrOut writes to stderr buffer",
			write: func(ios *IOStreams) {
				ios.ErrOut.Write([]byte("err-data"))
			},
			check: func(t *testing.T, stdout, stderr string) {
				assert.Empty(t, stdout)
				assert.Equal(t, "err-data", stderr)
			},
		},
		{
			name: "Both Out and ErrOut",
			write: func(ios *IOStreams) {
				ios.Out.Write([]byte("o"))
				ios.ErrOut.Write([]byte("e"))
			},
			check: func(t *testing.T, stdout, stderr string) {
				assert.Equal(t, "o", stdout)
				assert.Equal(t, "e", stderr)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ios, _, stdout, stderr := Test()
			tt.write(ios)
			tt.check(t, stdout.String(), stderr.String())
		})
	}
}

func TestSystem_ReturnsNonNilStreams(t *testing.T) {
	ios := System()

	assert.NotNil(t, ios)
	assert.NotNil(t, ios.In)
	assert.NotNil(t, ios.Out)
	assert.NotNil(t, ios.ErrOut)
}

func TestTTYSettersGetters(t *testing.T) {
	tests := []struct {
		name       string
		setStdin   bool
		setStdout  bool
		wantStdin  bool
		wantStdout bool
	}{
		{
			name:       "both false by default in test",
			wantStdin:  false,
			wantStdout: false,
		},
		{
			name:       "set stdin TTY true",
			setStdin:   true,
			wantStdin:  true,
			wantStdout: false,
		},
		{
			name:       "set stdout TTY true",
			setStdout:  true,
			wantStdin:  false,
			wantStdout: true,
		},
		{
			name:       "set both true",
			setStdin:   true,
			setStdout:  true,
			wantStdin:  true,
			wantStdout: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ios, _, _, _ := Test()

			ios.SetStdinTTY(tt.setStdin)
			ios.SetStdoutTTY(tt.setStdout)

			assert.Equal(t, tt.wantStdin, ios.IsStdinTTY())
			assert.Equal(t, tt.wantStdout, ios.IsStdoutTTY())
		})
	}
}

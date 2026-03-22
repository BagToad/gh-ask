package mcp

import (
	"testing"

	"github.com/bagtoad/gh-ask/pkg/cmdutil"
	"github.com/bagtoad/gh-ask/pkg/iostreams"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewCmdMCP_Use(t *testing.T) {
	ios, _, _, _ := iostreams.Test()
	f := &cmdutil.Factory{IOStreams: ios}

	cmd := NewCmdMCP(f, nil)
	assert.Equal(t, "mcp", cmd.Use)
	assert.True(t, cmd.Hidden)
}

func TestNewCmdMCP_RunFInjection(t *testing.T) {
	ios, _, _, _ := iostreams.Test()
	f := &cmdutil.Factory{IOStreams: ios}

	var called bool
	cmd := NewCmdMCP(f, func(opts *MCPOptions) error {
		called = true
		assert.NotNil(t, opts.IO)
		return nil
	})

	cmd.SetArgs([]string{})
	err := cmd.Execute()
	require.NoError(t, err)
	assert.True(t, called)
}

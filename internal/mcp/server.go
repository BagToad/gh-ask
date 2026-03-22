package mcp

import (
	"github.com/bagtoad/gh-ask/internal/comm"
	"github.com/bagtoad/gh-ask/internal/config"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

// NewServer builds an MCP server with all gh-ask tools registered.
func NewServer(commFactory func() (comm.Communicator, error), cfgLoader func() (*config.Config, error)) *sdkmcp.Server {
	srv := sdkmcp.NewServer(&sdkmcp.Implementation{
		Name:    "gh-ask",
		Version: "0.1.0",
	}, nil)

	registerTools(srv, commFactory, cfgLoader)
	return srv
}

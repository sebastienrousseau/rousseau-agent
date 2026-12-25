//go:build no_vertex

package vertex

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/sebastienrousseau/rousseau-agent/internal/model"
)

var errCompiledOut = errors.New("vertex: Google Vertex AI provider compiled out under -tags=no_vertex")

// Config mirrors the standard Vertex provider configuration.
type Config struct {
	Project         string
	Region          string
	Model           string
	CredentialsFile string
	MaxTokens       int64
}

// Provider is a stub when Vertex is compiled out.
type Provider struct{}

// New returns an error because Vertex is excluded from this build.
func New(_ context.Context, _ Config) (*Provider, error) { return nil, errCompiledOut }

// Name returns the provider identifier.
func (*Provider) Name() string { return "vertex" }

// Complete returns errCompiledOut.
func (*Provider) Complete(_ context.Context, _ model.Request) (model.Response, error) {
	return model.Response{}, errCompiledOut
}

// CompleteStructured returns errCompiledOut.
func (*Provider) CompleteStructured(_ context.Context, _ model.Request, _ map[string]any) (json.RawMessage, error) {
	return nil, errCompiledOut
}

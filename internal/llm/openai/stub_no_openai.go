//go:build no_openai

package openai

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/sebastienrousseau/rousseau-agent/internal/model"
)

var errCompiledOut = errors.New("openai: OpenAI-compatible provider compiled out under -tags=no_openai")

// Config mirrors the standard OpenAI provider configuration.
type Config struct {
	APIKey    string
	BaseURL   string
	Model     string
	MaxTokens int64
	Name      string
}

// Provider is a stub when OpenAI is compiled out.
type Provider struct{}

// New returns an error because OpenAI is excluded from this build.
func New(_ Config) (*Provider, error) { return nil, errCompiledOut }

// Name returns the provider identifier.
func (*Provider) Name() string { return "openai" }

// Complete returns errCompiledOut.
func (*Provider) Complete(_ context.Context, _ model.Request) (model.Response, error) {
	return model.Response{}, errCompiledOut
}

// CompleteStructured returns errCompiledOut.
func (*Provider) CompleteStructured(_ context.Context, _ model.Request, _ map[string]any) (json.RawMessage, error) {
	return nil, errCompiledOut
}

//go:build no_bedrock

package bedrock

import (
	"context"
	"errors"

	"github.com/sebastienrousseau/rousseau-agent/internal/model"
)

var errCompiledOut = errors.New("bedrock: AWS Bedrock provider compiled out under -tags=no_bedrock")

// Config mirrors the standard Bedrock provider configuration.
type Config struct {
	Region    string
	Model     string
	Profile   string
	MaxTokens int64
}

// Provider is a stub when AWS Bedrock is compiled out.
type Provider struct{}

// New returns an error because Bedrock is excluded from this build.
func New(_ context.Context, _ Config) (*Provider, error) {
	return nil, errCompiledOut
}

// Name returns the provider identifier.
func (*Provider) Name() string { return "bedrock" }

// Complete returns errCompiledOut.
func (*Provider) Complete(_ context.Context, _ model.Request) (model.Response, error) {
	return model.Response{}, errCompiledOut
}

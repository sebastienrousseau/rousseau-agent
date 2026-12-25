//go:build no_opa

package opa

import (
	"context"
	"errors"

	"github.com/sebastienrousseau/rousseau-agent/internal/agent"
)

var errCompiledOut = errors.New("opa: Rego policy engine compiled out under -tags=no_opa")

// Config mirrors the standard OPA approver configuration.
type Config struct {
	Policy     string
	Query      string
	ModuleName string
}

// Approver is a fail-closed stub when OPA is compiled out.
type Approver struct{}

// NewApprover returns an error because OPA is excluded from this build.
func NewApprover(_ context.Context, _ Config, _ agent.Approver) (*Approver, error) {
	return nil, errCompiledOut
}

// Approve fails closed when OPA is compiled out.
func (*Approver) Approve(_ context.Context, _ agent.ApprovalRequest) (agent.Decision, string) {
	return agent.DecisionDeny, errCompiledOut.Error()
}

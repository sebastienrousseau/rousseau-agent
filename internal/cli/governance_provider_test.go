package cli

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sebastienrousseau/rousseau-agent/internal/config"
	"github.com/sebastienrousseau/rousseau-agent/internal/license"
)

type stubChecker struct {
	gov bool
}

func (s stubChecker) IsEnabled(f license.Feature) bool {
	return s.gov && f == license.FeatureGovernanceAdvanced
}

func (stubChecker) Info() license.Info {
	return license.Info{Valid: true, Tier: license.TierEnterprise}
}
func (stubChecker) Tier() license.Tier { return license.TierEnterprise }

func TestRequireGovernanceProvider(t *testing.T) {
	govCfg := func(provider string, optIn bool) *config.Config {
		return &config.Config{
			Provider:  provider,
			ClaudeCLI: config.ClaudeCLIConfig{AllowLicensedGovernance: optIn},
			Agent: config.AgentConfig{
				Approver: config.ApproverConfig{
					OPA: config.OPAConfig{PolicyFile: "/etc/rousseau/policy.rego"},
				},
			},
		}
	}

	// Unlicensed prosumer claudecli stays allowed.
	require.NoError(t, requireGovernanceProvider(govCfg("claudecli", false), stubChecker{gov: false}))
	// Licensed governance with API provider is allowed.
	require.NoError(t, requireGovernanceProvider(govCfg("anthropic", false), stubChecker{gov: true}))
	// Licensed governance without rules stays allowed.
	require.NoError(t, requireGovernanceProvider(&config.Config{Provider: "claudecli"}, stubChecker{gov: true}))
	// Licensed governance + rules with claudecli fails closed by default.
	err := requireGovernanceProvider(govCfg("claudecli", false), stubChecker{gov: true})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "requires an API provider")
	// Explicit opt-in allows claudecli.
	require.NoError(t, requireGovernanceProvider(govCfg("claudecli", true), stubChecker{gov: true}))
}

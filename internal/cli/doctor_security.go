package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/sebastienrousseau/rousseau-agent/internal/config"
	"github.com/sebastienrousseau/rousseau-agent/internal/license"
)

func runDoctorCmd(cmd *cobra.Command, opts *Options, asJSON, security bool, quadlet string) error {
	w := cmd.OutOrStdout()
	var results []diagResult
	if security {
		results = runSecurityChecks(opts.Config, quadlet)
	} else {
		results = runChecks(cmd.Context(), opts.Config, license.Load(license.Source{}, nil))
	}
	if asJSON {
		if err := renderJSON(w, results); err != nil {
			return err
		}
	} else {
		renderReport(w, results)
	}
	if failed := failedChecks(results); len(failed) > 0 {
		return fmt.Errorf("%d check(s) failed: %s", len(failed), strings.Join(failed, ", "))
	}
	return nil
}

// runSecurityChecks audits the security posture of the active config and
// (when quadletPath is non-empty) a Podman Quadlet unit file. It fails
// closed on Network=host, writable host ~/.claude mounts, and disabled
// rate limiting so both live hosts (P0.5) and CI soak (P1.17) verify
// deployment posture with one command.
func runSecurityChecks(cfg *config.Config, quadletPath string) []diagResult {
	var out []diagResult
	if cfg != nil {
		rl := strings.TrimSpace(strings.ToLower(cfg.RateLimit.Default))
		if rl == "off" || rl == "0" || rl == "none" {
			out = append(out, diagResult{Name: "security.ratelimit", Status: "warn", Detail: "default rate limit explicitly disabled"})
		} else {
			out = append(out, diagResult{Name: "security.ratelimit", Status: "ok", Detail: "per-sender rate limit active"})
		}
		if cfg.ClaudeCLI.Bare {
			out = append(out, diagResult{Name: "security.policy_bridge", Status: "fail", Detail: "claudecli.bare disables PreToolUse policy bridge"})
		} else {
			out = append(out, diagResult{Name: "security.policy_bridge", Status: "ok", Detail: "policy bridge not bypassed by bare mode"})
		}
	}
	if quadletPath != "" {
		out = append(out, auditQuadletFile(quadletPath)...)
	}
	return out
}

func auditQuadletFile(path string) []diagResult {
	raw, err := os.ReadFile(path) //nolint:gosec // operator-provided quadlet path
	if err != nil {
		return []diagResult{{Name: "security.quadlet", Status: "fail", Detail: fmt.Sprintf("read %s: %v", path, err)}}
	}
	text := string(raw)
	var out []diagResult
	if containsUncommented(text, "Network=host") {
		out = append(out, diagResult{Name: "security.quadlet.network", Status: "fail", Detail: "Network=host exposes host network namespace; use Network=pasta"})
	} else {
		out = append(out, diagResult{Name: "security.quadlet.network", Status: "ok", Detail: "Network=host not enabled"})
	}
	if hasWritableClaudeMount(text) {
		out = append(out, diagResult{Name: "security.quadlet.claude_mount", Status: "fail", Detail: "writable host .claude mount detected; mount read-only or use container-owned CLAUDE_CONFIG_DIR"})
	} else {
		out = append(out, diagResult{Name: "security.quadlet.claude_mount", Status: "ok", Detail: "no writable host .claude bind mount"})
	}
	return out
}

func containsUncommented(text, needle string) bool {
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.Contains(trimmed, needle) {
			return true
		}
	}
	return false
}

func hasWritableClaudeMount(text string) bool {
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "Volume=") {
			continue
		}
		spec := strings.TrimPrefix(trimmed, "Volume=")
		parts := strings.Split(spec, ":")
		if len(parts) < 2 {
			continue
		}
		hostSrc := parts[0]
		opts := ""
		if len(parts) >= 3 {
			opts = parts[2]
		}
		isHostClaude := strings.Contains(hostSrc, "/.claude") || strings.HasSuffix(hostSrc, ".claude")
		isReadOnly := strings.Contains(","+opts+",", ",ro,")
		if isHostClaude && !isReadOnly {
			return true
		}
	}
	return false
}

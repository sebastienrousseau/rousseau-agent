package license

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestEmbeddedRawKeys_ValidatesSignedReleaseToken verifies that setting
// RawKeys via -ldflags makes offline enterprise tokens verify and unlock
// paid features (D1 / P0.14).
func TestEmbeddedRawKeys_ValidatesSignedReleaseToken(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)

	orig := RawKeys
	t.Cleanup(func() { RawKeys = orig })
	RawKeys = base64.StdEncoding.EncodeToString(pub)

	keys := EmbeddedPublicKeys()
	require.Len(t, keys, 1)
	assert.Equal(t, pub, keys[0])

	tok := signTestToken(t, priv, TierEnterprise, time.Now().Add(90*24*time.Hour),
		FeatureSSO, FeatureAuditEgress, FeatureGovernanceAdvanced)

	t.Setenv("ROUSSEAU_LICENSE_KEY", tok)
	checker := Load(Source{}, silentLogger())
	assert.True(t, checker.Info().Valid)
	assert.True(t, checker.IsEnabled(FeatureSSO))
	assert.True(t, checker.IsEnabled(FeatureAuditEgress))
	assert.True(t, checker.IsEnabled(FeatureGovernanceAdvanced))
}

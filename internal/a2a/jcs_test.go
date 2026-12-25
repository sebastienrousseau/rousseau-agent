package a2a

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJCSCanonical_SortsKeysAndDisablesHTMLEscaping(t *testing.T) {
	in := map[string]any{
		"z":    1,
		"a":    "x<y>&z",
		"bool": true,
		"nil":  nil,
		"arr":  []any{0, 1.5, map[string]any{"b": 2, "a": 1}},
	}
	got, err := jcsCanonical(in)
	require.NoError(t, err)
	assert.Equal(t, `{"a":"x<y>&z","arr":[0,1.5,{"a":1,"b":2}],"bool":true,"nil":null,"z":1}`, string(got))
}

func TestVerifyAgentCard_MatchesKidAndUsesJCS(t *testing.T) {
	pub1, priv1, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	pub2, _, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)

	card := AgentCard{Name: "rousseau", URL: "https://example.com/a2a", Version: "0.0.18"}
	signed, err := SignAgentCard(card, priv1)
	require.NoError(t, err)
	require.NoError(t, VerifyAgentCard(signed, []ed25519.PublicKey{pub2, pub1}))

	// Explicit kid match must reject wrong signature.
	assert.False(t, verifyWithKid([]ed25519.PublicKey{pub1}, base64.RawURLEncoding.EncodeToString(pub1), []byte("msg"), []byte("bad")))
	// Unknown kid falls through and returns false when signature is invalid.
	assert.False(t, verifyWithKid([]ed25519.PublicKey{pub1}, "unknown-kid", []byte("msg"), []byte("bad")))
}

func TestJCSCanonical_EdgeCases(t *testing.T) {
	got, err := jcsCanonical(map[string]any{
		"f":   false,
		"neg": math.Copysign(0, -1),
		"int": int64(42),
	})
	require.NoError(t, err)
	assert.Equal(t, `{"f":false,"int":42,"neg":0}`, string(got))

	_, err = jcsCanonical(make(chan int))
	require.Error(t, err)

	var buf bytes.Buffer
	require.Error(t, writeJCS(&buf, struct{}{}))
	require.Error(t, writeJCSNumber(&buf, json.Number("not-a-number")))
	require.Error(t, writeJCSArray(&buf, []any{struct{}{}}))
	require.Error(t, writeJCSObject(&buf, map[string]any{"k": struct{}{}}))
}

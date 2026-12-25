package cli

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRootHelp_DescribesGovernedDaemon(t *testing.T) {
	root := NewRoot(&Options{})
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs([]string{"--help"})

	require.NoError(t, root.Execute())
	text := out.String()
	assert.Contains(t, text, "self-hosted AI agent daemon for regulated environments")
	assert.NotContains(t, text, "coding assistant that runs in your terminal")

	initCmd, _, err := root.Find([]string{"init"})
	require.NoError(t, err)
	assert.Contains(t, initCmd.Deprecated, "rousseau setup")
}

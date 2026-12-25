package skills

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestBundledSkills_ValidFrontmatter verifies every bundled Markdown
// skill under ../../skills/ parses cleanly with a non-empty name,
// description, triggers, and body (P2.8).
func TestBundledSkills_ValidFrontmatter(t *testing.T) {
	dir := filepath.Join("..", "..", "skills")
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)

	var mdCount int
	for _, e := range entries {
		if e.IsDir() || e.Name() == "README.md" || filepath.Ext(e.Name()) != ".md" {
			continue
		}
		mdCount++
	}
	require.GreaterOrEqual(t, mdCount, 4, "expected at least 4 bundled skills")

	loaded, err := Load(dir)
	require.NoError(t, err)
	var valid int
	for _, sk := range loaded {
		if sk.Name == "README" {
			continue
		}
		valid++
		assert.NotEmpty(t, sk.Name, "skill name must be set")
		assert.NotEmpty(t, sk.Description, "skill %s description must be set", sk.Name)
		assert.NotEmpty(t, sk.Triggers, "skill %s triggers must be set", sk.Name)
		assert.NotEmpty(t, sk.Body, "skill %s body must be set", sk.Name)
	}
	assert.Equal(t, mdCount, valid)
}

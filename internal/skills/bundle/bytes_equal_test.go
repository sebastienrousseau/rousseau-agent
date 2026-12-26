// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: Apache-2.0 OR MIT

package bundle

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBytesEqual(t *testing.T) {
	assert.True(t, bytesEqual([]byte("abc"), []byte("abc")))
	assert.False(t, bytesEqual([]byte("ab"), []byte("abc")))
	assert.False(t, bytesEqual([]byte("abc"), []byte("abd")))
}

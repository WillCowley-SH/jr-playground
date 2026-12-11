package settings

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBatchSize_ShouldReturnSize_WhenSettingIsANumber(t *testing.T) {
	// Act
	size, err := BatchSize("50")

	// Assert
	require.NoError(t, err)
	assert.Equal(t, 50, size)
}

func TestBatchSize_ShouldReturnError_WhenSettingIsNotANumber(t *testing.T) {
	// Act
	_, err := BatchSize("fifty")

	// Assert
	assert.Error(t, err)
}

package submission

import (
	"io"
	"log/slog"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSubmit_ShouldSaveClaim_WhenAmountIsValid(t *testing.T) {
	// Arrange
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	store := NewStore()

	// Act
	id, err := Submit(logger, store, "M-1001", "9500")

	// Assert
	require.NoError(t, err)
	claim, found := store.Claim(id)
	assert.True(t, found)
	assert.Equal(t, 9500, claim.AmountPence)
}

func TestStatusFor_ShouldReturnBadRequest_WhenAmountIsInvalid(t *testing.T) {
	// Arrange
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	// Act
	_, err := Submit(logger, NewStore(), "M-1001", "0")

	// Assert
	assert.Equal(t, http.StatusBadRequest, StatusFor(err))
}

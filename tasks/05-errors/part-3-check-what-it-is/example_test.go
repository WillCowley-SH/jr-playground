package claimapi

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStatusFor_ShouldReturnNotFound_WhenErrorIsWrapped(t *testing.T) {
	// Arrange
	err := fmt.Errorf("get claim C-1: %w", ErrClaimNotFound)

	// Act and assert
	assert.Equal(t, http.StatusNotFound, StatusFor(err))
}

func TestStatusFor_ShouldReturnBadRequest_WhenValidationFails(t *testing.T) {
	// Arrange
	err := fmt.Errorf("submit claim: %w", Validate(Claim{MemberID: "M-1001"}))

	// Act and assert
	assert.Equal(t, http.StatusBadRequest, StatusFor(err))
}

func TestValidate_ShouldSayWhichField_WhenAmountIsMissing(t *testing.T) {
	// Act
	err := Validate(Claim{MemberID: "M-1001"})

	// Assert
	var validationError *ValidationError
	require.ErrorAs(t, err, &validationError)
	assert.Equal(t, "amount", validationError.Field)
}

func TestStatusFor_ShouldReturnServerError_WhenErrorIsUnexpected(t *testing.T) {
	// Act and assert
	assert.Equal(t, http.StatusInternalServerError, StatusFor(errors.New("database unavailable")))
}

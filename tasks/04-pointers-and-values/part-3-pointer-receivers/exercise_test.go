package cover

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInvoice_TotalPence_ShouldAddUpLines(t *testing.T) {
	// Arrange
	invoice := Invoice{DentistID: "D-1", lines: []InvoiceLine{{"filling", 9500}, {"x-ray", 3000}}}

	// Act and assert
	assert.Equal(t, 12500, invoice.TotalPence())
}

// ✏️ YOUR TURN: add your test for AddLine here.

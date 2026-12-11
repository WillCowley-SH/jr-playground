package cover

// ✏️ YOUR TURN: AddLine doesn't work. Write a test that shows it, then fix it,
// and make the receivers consistent.

// InvoiceLine is one treatment on a dentist's invoice.
type InvoiceLine struct {
	Treatment   string
	AmountPence int
}

// Invoice is a dentist's bill for one visit.
type Invoice struct {
	DentistID string
	lines     []InvoiceLine
}

// AddLine adds a treatment to the invoice.
func (invoice Invoice) AddLine(line InvoiceLine) {
	invoice.lines = append(invoice.lines, line)
}

// TotalPence returns the total of every line.
func (invoice *Invoice) TotalPence() int {
	total := 0
	for _, line := range invoice.lines {
		total += line.AmountPence
	}
	return total
}

// LineCount returns how many treatments are on the invoice.
func (invoice Invoice) LineCount() int {
	return len(invoice.lines)
}

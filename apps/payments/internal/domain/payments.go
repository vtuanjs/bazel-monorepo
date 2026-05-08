package domain

// Payment represents a payment record.
type Payment struct {
	ID          string
	AmountCents int64
	Currency    string
	Status      string
}

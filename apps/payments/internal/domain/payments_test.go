package domain

import "testing"

func TestPayment_fields(t *testing.T) {
	p := Payment{
		ID:          "pay_123",
		AmountCents: 1000,
		Currency:    "USD",
		Status:      "pending",
	}
	if p.ID != "pay_123" {
		t.Errorf("ID = %q, want %q", p.ID, "pay_123")
	}
	if p.AmountCents != 1000 {
		t.Errorf("AmountCents = %d, want 1000", p.AmountCents)
	}
	if p.Currency != "USD" {
		t.Errorf("Currency = %q, want %q", p.Currency, "USD")
	}
	if p.Status != "pending" {
		t.Errorf("Status = %q, want %q", p.Status, "pending")
	}
}

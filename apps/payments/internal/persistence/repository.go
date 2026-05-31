package persistence

import "github.com/vtuanjsorg/monorepo/apps/payments/internal/domain"

// Repository defines the payments persistence interface.
type Repository interface {
	GetPayment(id string) (*domain.Payment, error)
	ListPayments() ([]*domain.Payment, error)
}

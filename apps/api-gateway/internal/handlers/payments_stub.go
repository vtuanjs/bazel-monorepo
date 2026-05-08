package handlers

import (
	"encoding/json"
	"net/http"

	paymentsv1 "github.com/vtuanjsorg/libs/go/buf/payments/v1"
)

// handleGetPayment is a stub that demonstrates the Go proto import chain.
// In production this would delegate to the payments gRPC service.
func (s *Server) handleGetPayment(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	p := &paymentsv1.Payment{
		Id:          id,
		AmountCents: 0,
		Currency:    "USD",
		Status:      "stub",
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p) //nolint:errcheck
}

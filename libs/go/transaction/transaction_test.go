package transaction_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

func TestTxFromCtx_NoTxInCtx(t *testing.T) {
	if got := transaction.TxFromCtx(context.Background()); got != nil {
		t.Fatalf("expected nil, got %v", got)
	}
}

func TestSetTx_NilPointerIsNil(t *testing.T) {
	// A nil *sql.Tx stored via SetTx must be returned as nil by TxFromCtx,
	// so WithTx still opens a new transaction in that case.
	ctx := transaction.SetTx(context.Background(), (*sql.Tx)(nil))
	if got := transaction.TxFromCtx(ctx); got != nil {
		t.Fatalf("expected nil for nil tx pointer, got %v", got)
	}
}

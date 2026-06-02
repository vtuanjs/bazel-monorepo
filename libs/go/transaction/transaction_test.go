package transaction_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

func TestTxFromCtx_NoTxInCtx(t *testing.T) {
	assert.Nil(t, transaction.TxFromCtx(context.Background()))
}

func TestSetTx_NilPointerIsNil(t *testing.T) {
	// A nil *sql.Tx stored via SetTx must be returned as nil by TxFromCtx,
	// so WithTx still opens a new transaction in that case.
	ctx := transaction.SetTx(context.Background(), (*sql.Tx)(nil))
	assert.Nil(t, transaction.TxFromCtx(ctx))
}

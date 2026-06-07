package transaction

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTxFromCtx_NoTxInCtx(t *testing.T) {
	assert.Nil(t, TxFromCtx(context.Background()))
}

func TestSetTx_NilPointerIsNil(t *testing.T) {
	// A nil *sql.Tx stored via SetTx must be returned as nil by TxFromCtx,
	// so WithTx still opens a new transaction in that case.
	ctx := SetTx(context.Background(), (*sql.Tx)(nil))
	assert.Nil(t, TxFromCtx(ctx))
}

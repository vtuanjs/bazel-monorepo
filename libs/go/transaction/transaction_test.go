package transaction

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTxFromCtx_NoTxInCtx(t *testing.T) {
	assert.Nil(t, TxFromCtx(context.Background()))
}

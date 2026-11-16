package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestCreateInventoryTransInput_ValidateForCreate(t *testing.T) {
	t.Parallel()

	t.Run("return nil when type is INBOUND_IN", func(t *testing.T) {
		err := CreateInventoryTransInput{Type: TransInboundIn}.ValidateForCreate()
		assert.NoError(t, err)
	})

	t.Run("return not creatable error when type is not INBOUND_IN", func(t *testing.T) {
		err := CreateInventoryTransInput{Type: TransAdjustIn}.ValidateForCreate()
		assert.True(t, errs.IsKey(err, "INVENTORY_TRANS_TYPE_NOT_CREATABLE"))
	})
}

func TestCreateInventoryTransInput_ValidateForIncrease(t *testing.T) {
	t.Parallel()

	t.Run("return nil when inventory id is set", func(t *testing.T) {
		err := CreateInventoryTransInput{InventoryID: "inv-1"}.ValidateForIncrease()
		assert.NoError(t, err)
	})

	t.Run("return inventory id required error when inventory id is empty", func(t *testing.T) {
		err := CreateInventoryTransInput{}.ValidateForIncrease()
		assert.True(t, errs.IsKey(err, "INVENTORY_ID_REQUIRED"))
	})
}

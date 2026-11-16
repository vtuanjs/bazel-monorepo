package domain

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestInventory_ApplyMovement(t *testing.T) {
	t.Parallel()

	t.Run("return nil and add signed deltas when balance stays non-negative", func(t *testing.T) {
		inv := &Inventory{
			Quantity: decimal.NewFromInt(10),
			Volume:   decPtr(decimal.NewFromInt(5)),
			Weight:   decPtr(decimal.NewFromInt(8)),
		}
		trans := InventoryTrans{
			Quantity: decimal.NewFromInt(-4),
			Volume:   decPtr(decimal.NewFromInt(-2)),
			Weight:   decPtr(decimal.NewFromInt(-3)),
		}
		err := inv.ApplyMovement(trans, "actor-1")
		assert.NoError(t, err)
		assert.True(t, decimal.NewFromInt(6).Equal(inv.Quantity))
		assert.True(t, decimal.NewFromInt(3).Equal(*inv.Volume))
		assert.True(t, decimal.NewFromInt(5).Equal(*inv.Weight))
		assert.Equal(t, "actor-1", *inv.UpdatedByID)
	})

	t.Run("return nil and treat nil volume and weight as zero when pointers are nil", func(t *testing.T) {
		inv := &Inventory{Quantity: decimal.NewFromInt(1)}
		trans := InventoryTrans{Quantity: decimal.NewFromInt(2), Volume: decPtr(decimal.NewFromInt(7))}
		err := inv.ApplyMovement(trans, "actor-1")
		assert.NoError(t, err)
		assert.True(t, decimal.NewFromInt(3).Equal(inv.Quantity))
		assert.True(t, decimal.NewFromInt(7).Equal(*inv.Volume))
		assert.True(t, decimal.Zero.Equal(*inv.Weight))
	})

	t.Run("return nil when balance reaches exactly zero", func(t *testing.T) {
		inv := &Inventory{Quantity: decimal.NewFromInt(4)}
		err := inv.ApplyMovement(InventoryTrans{Quantity: decimal.NewFromInt(-4)}, "actor-1")
		assert.NoError(t, err)
		assert.True(t, inv.Quantity.IsZero())
	})

	t.Run("return balance negative error and leave balance untouched when movement overdraws", func(t *testing.T) {
		inv := &Inventory{Quantity: decimal.NewFromInt(3)}
		err := inv.ApplyMovement(InventoryTrans{Quantity: decimal.NewFromInt(-5)}, "actor-1")
		assert.True(t, errs.IsKey(err, "INVENTORY_BALANCE_NEGATIVE"))
		assert.True(t, decimal.NewFromInt(3).Equal(inv.Quantity))
		assert.Nil(t, inv.UpdatedByID)
	})
}

package repository

import (
	"context"
	"errors"

	"github.com/shopspring/decimal"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/domain"
	invdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

type inventoryRepo struct {
	db database.Pool
	q  invdb.Querier
}

// NewPostgres returns a domain.InventoryRepository backed by Postgres.
func NewPostgres(db database.Pool) domain.InventoryRepository {
	return &inventoryRepo{db: db, q: invdb.New()}
}

func (r *inventoryRepo) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
}

func bytesFromPtr(p *[]byte) []byte {
	if p == nil {
		return nil
	}
	return *p
}

func bytesToPtr(b []byte) *[]byte {
	if len(b) == 0 {
		return nil
	}
	return &b
}

// inventoryToDomain maps a db.Inventory to a domain.Inventory.
func inventoryToDomain(row invdb.Inventory) domain.Inventory {
	return domain.Inventory{
		ID:                 row.ID,
		OrgID:              row.OrgID,
		ItemReceivedDate:   row.ItemReceivedDate,
		BatchNo:            row.BatchNo,
		CustomerID:         row.CustomerID,
		CustomerCode:       row.CustomerCode,
		ItemCode:           row.ItemCode,
		ItemPackageHU:      bytesFromPtr(row.ItemPackageHu),
		ItemName:           row.ItemName,
		ItemProductionDate: row.ItemProductionDate,
		ItemExpiryDate:     row.ItemExpiryDate,
		Quantity:           row.Quantity,
		RefID:              row.RefID,
		RefCode:            row.RefCode,
		LotNo:              row.LotNo,
		Volume:             row.Volume,
		Weight:             row.Weight,
		CreatedAt:          row.CreatedAt,
		UpdatedAt:          row.UpdatedAt,
		DeletedAt:          row.DeletedAt,
		Version:            row.Version,
		CreatedByID:        row.CreatedByID,
		UpdatedByID:        row.UpdatedByID,
	}
}

func (r *inventoryRepo) getByID(ctx context.Context, id string, forUpdate bool) (*domain.Inventory, error) {
	db := r.getDB(ctx)
	var row *invdb.Inventory
	var err error
	if forUpdate {
		row, err = r.q.GetInventoryByIDForUpdate(ctx, db, invdb.GetInventoryByIDForUpdateParams{ID: id})
	} else {
		row, err = r.q.GetInventoryByID(ctx, db, invdb.GetInventoryByIDParams{ID: id})
	}
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("INVENTORY_NOT_FOUND", "inventory not found", nil)
	}
	result := inventoryToDomain(*row)
	return &result, nil
}

func (r *inventoryRepo) GetInventoryByID(ctx context.Context, id string) (*domain.Inventory, error) {
	return r.getByID(ctx, id, false)
}

func (r *inventoryRepo) GetInventoryByIDForUpdate(ctx context.Context, id string) (*domain.Inventory, error) {
	return r.getByID(ctx, id, true)
}

func (r *inventoryRepo) InsertInventory(ctx context.Context, inv *domain.Inventory) (*domain.Inventory, error) {
	row, err := r.q.InsertInventory(ctx, r.getDB(ctx), invdb.InsertInventoryParams{
		ID:                 inv.ID,
		OrgID:              inv.OrgID,
		ItemReceivedDate:   inv.ItemReceivedDate,
		BatchNo:            inv.BatchNo,
		CustomerID:         inv.CustomerID,
		CustomerCode:       inv.CustomerCode,
		ItemCode:           inv.ItemCode,
		ItemPackageHu:      bytesToPtr(inv.ItemPackageHU),
		ItemName:           inv.ItemName,
		ItemProductionDate: inv.ItemProductionDate,
		ItemExpiryDate:     inv.ItemExpiryDate,
		Quantity:           inv.Quantity,
		RefID:              inv.RefID,
		RefCode:            inv.RefCode,
		LotNo:              inv.LotNo,
		Volume:             inv.Volume,
		Weight:             inv.Weight,
		CreatedByID:        inv.CreatedByID,
		UpdatedByID:        inv.UpdatedByID,
	})
	if err != nil {
		return nil, err
	}
	result := inventoryToDomain(*row)
	return &result, nil
}

func (r *inventoryRepo) UpdateInventoryBalance(ctx context.Context, id string, quantity decimal.Decimal, volume, weight *decimal.Decimal, actorID string) (*domain.Inventory, error) {
	row, err := r.q.UpdateInventoryBalance(ctx, r.getDB(ctx), invdb.UpdateInventoryBalanceParams{
		ID:          id,
		Quantity:    quantity,
		Volume:      volume,
		Weight:      weight,
		UpdatedByID: &actorID,
	})
	if err != nil {
		// A version-guarded UPDATE ... RETURNING that matched no row yields raw
		// ErrNoRows; here the row is loaded+locked first, so this only happens if
		// it was concurrently soft-deleted → concurrent update (retried), so the re-load reports NotFound.
		if errors.Is(err, database.ErrNoRows) {
			return nil, errs.NewConcurrentUpdateError("INVENTORY_UPDATE_CONFLICT", "inventory was updated by another transaction, please retry", nil)
		}
		return nil, err
	}
	result := inventoryToDomain(*row)
	return &result, nil
}

func (r *inventoryRepo) InsertInventoryTrans(ctx context.Context, trans *domain.InventoryTrans) (*domain.InventoryTrans, error) {
	row, err := r.q.InsertInventoryTrans(ctx, r.getDB(ctx), invdb.InsertInventoryTransParams{
		ID:                 trans.ID,
		OrgID:              trans.OrgID,
		InventoryID:        trans.InventoryID,
		Weight:             trans.Weight,
		Volume:             trans.Volume,
		ItemReceivedDate:   trans.ItemReceivedDate,
		BatchNo:            trans.BatchNo,
		CustomerID:         trans.CustomerID,
		CustomerCode:       trans.CustomerCode,
		ItemCode:           trans.ItemCode,
		ItemPackageHu:      bytesToPtr(trans.ItemPackageHU),
		ItemProductionDate: trans.ItemProductionDate,
		ItemExpiryDate:     trans.ItemExpiryDate,
		LocationID:         trans.LocationID,
		LocationCode:       trans.LocationCode,
		Quantity:           trans.Quantity,
		Type:               invdb.InventoryTransType(trans.Type),
		RefID:              trans.RefID,
		RefCode:            trans.RefCode,
		TransactionID:      trans.TransactionID,
		Rfids:              trans.Rfids,
		PickPackageHuID:    trans.PickPackageHUID,
		PickQuantity:       trans.PickQuantity,
		LotNo:              trans.LotNo,
		CreatedByID:        trans.CreatedByID,
		UpdatedByID:        trans.UpdatedByID,
	})
	if err != nil {
		// ON CONFLICT DO NOTHING RETURNING yields no row for a duplicate
		// transaction_id → idempotent no-op (swallowed).
		if errors.Is(err, database.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	result := *trans
	result.ID = row.ID
	result.Version = row.Version
	result.CreatedAt = row.CreatedAt
	return &result, nil
}

func (r *inventoryRepo) InventoryTransExists(ctx context.Context, orgID, transactionID string) (bool, error) {
	return r.q.InventoryTransExists(ctx, r.getDB(ctx), invdb.InventoryTransExistsParams{
		OrgID:         orgID,
		TransactionID: transactionID,
	})
}

func (r *inventoryRepo) UpsertInventoryPeriod(ctx context.Context, period *domain.InventoryPeriod) (*domain.InventoryPeriod, error) {
	row, err := r.q.UpsertInventoryPeriod(ctx, r.getDB(ctx), invdb.UpsertInventoryPeriodParams{
		ID:             period.ID,
		OrgID:          period.OrgID,
		StartPeriod:    period.StartPeriod,
		EndPeriod:      period.EndPeriod,
		CustomerID:     period.CustomerID,
		CustomerCode:   period.CustomerCode,
		ItemCode:       period.ItemCode,
		ItemPackageHu:  bytesToPtr(period.ItemPackageHU),
		Period:         &period.Period,
		ImportInPeriod: period.ImportInPeriod,
		ExportInPeriod: period.ExportInPeriod,
		StartStock:     period.StartStock,
		EndStock:       period.EndStock,
		Locations:      bytesToPtr(period.Locations),
		CreatedByID:    period.CreatedByID,
		UpdatedByID:    period.UpdatedByID,
	})
	if err != nil {
		return nil, err
	}
	result := *period
	result.ID = row.ID
	result.Version = row.Version
	result.CreatedAt = row.CreatedAt
	result.UpdatedAt = row.UpdatedAt
	return &result, nil
}

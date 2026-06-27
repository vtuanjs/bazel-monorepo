package usecase

import (
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/unit_load/domain"
	uldb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/unit_load/repository/db"
)

func itemsFromPtr(p *[]byte) []byte {
	if p == nil {
		return nil
	}
	return *p
}

func getByIDRowToOutput(row uldb.GetUnitLoadByIDRow) *domain.UnitLoadOutput {
	return &domain.UnitLoadOutput{
		ID:        row.ID,
		OrgID:     row.OrgID,
		Code:      row.Code,
		Status:    domain.UnitLoadStatus(row.Status),
		Items:     itemsFromPtr(row.Items),
		Version:   row.Version,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func listRowToOutput(row uldb.ListUnitLoadsRow) domain.UnitLoadOutput {
	return domain.UnitLoadOutput{
		ID:        row.ID,
		OrgID:     row.OrgID,
		Code:      row.Code,
		Status:    domain.UnitLoadStatus(row.Status),
		Items:     itemsFromPtr(row.Items),
		Version:   row.Version,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

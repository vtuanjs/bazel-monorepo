package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// ResyncMetadata seeds this org's system reference data. It is idempotent:
// entries that already exist are skipped, so it is safe to call on every org
// bootstrap and again after the catalog grows.
//
// Legacy equivalent: POST /metadata/re-sync -> generateDataTask. The legacy
// handler also created the INBOUND and DAMAGED warehouse zones as a
// best-effort side call (errors swallowed); zone bootstrap belongs to the
// org-provisioning consumer rather than this RPC and is not reproduced here.
func (c *command) ResyncMetadata(ctx context.Context, in domain.ResyncMetadataInput) (int32, error) {
	actorID := cserver.UserIDFromCtx(ctx)

	var created int32
	err := transaction.WithTx(ctx, c.db, func(txCtx context.Context) error {
		created = 0
		for _, e := range systemCatalog {
			m := domain.Metadata{
				ID:          idutil.Uuidv7(),
				OrgID:       in.OrgID,
				Vi:          e.Vi,
				En:          e.En,
				Type:        e.Type,
				System:      true,
				No:          e.No,
				CreatedByID: &actorID,
				UpdatedByID: &actorID,
			}
			if e.Abr != "" {
				abr := e.Abr
				m.Abr = &abr
			}

			inserted, err := c.repo.InsertSystemMetadata(txCtx, &m)
			if err != nil {
				return err
			}
			if inserted {
				created++
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return created, nil
}

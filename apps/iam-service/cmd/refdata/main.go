// Command refdata seeds the iam-service global reference catalogs — config
// keys, feature flags, roles, and rule labels/fields — from the YAML embedded
// in this binary.
//
// Run it after a deploy, the same way goose migrations are run. Rows are
// upserted by slug id, but on conflict only name/description are synced;
// behavioral fields are seeded once and then owned by the API/UI. An unchanged
// row is a no-op, so re-running is always safe. Environment differences come
// from the YAML on the deployed git branch, not from flags.
package main

import (
	"context"
	"log"

	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/config"
	"github.com/vtuanjsorg/monorepo/apps/iam-service/refdata"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("refdata: load config: %v", err)
	}
	if cfg.Database.URL == "" {
		log.Fatal("refdata: DATABASE_URL is not set")
	}

	ctx := context.Background()
	pool, err := database.Connect(ctx, &database.Config{URL: cfg.Database.URL})
	if err != nil {
		log.Fatalf("refdata: connect db: %v", err)
	}
	defer pool.Close()

	if err := refdata.Run(ctx, pool); err != nil {
		log.Fatalf("refdata: %v", err)
	}
	log.Println("refdata: catalogs applied")
}

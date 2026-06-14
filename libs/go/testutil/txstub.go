package testutil

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// stubTx satisfies database.DBTX (= pgx.Tx) so transaction.WithTx finds a tx in
// the context and runs its callback inline — no real pool/Begin is needed. The
// embedded interface is nil and never invoked, because in usecase unit tests the
// repository calls inside the callback are mocked at the interface level.
type stubTx struct{ database.DBTX }

// StubTxCtx returns a context carrying a stub transaction so a command usecase's
// transaction.WithTx(ctx, c.db, fn) executes fn inline even when c.db is nil.
//
// Use it in usecase unit tests that exercise a method which wraps work in
// transaction.WithTx (otherwise WithTx calls Begin on the nil pool and panics):
//
//	ctx := testutil.StubTxCtx(context.Background())
func StubTxCtx(ctx context.Context) context.Context {
	return transaction.SetTx(ctx, stubTx{})
}

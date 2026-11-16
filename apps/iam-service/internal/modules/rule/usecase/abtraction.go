package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/domain"
	ruledb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/repository/db"
)

type Command struct {
	repo   domain.RuleRepository
	engine *ruleEngine
}

// NewCommand takes only the repository: the write path delegates transaction
// handling to the repo (RetryUpdate*), so the command holds no db/getDB. The
// engine is used to validate rule expressions before persisting.
func NewCommand(repo domain.RuleRepository) *Command {
	return &Command{repo: repo, engine: newRuleEngine()}
}

// resolveCondition produces the CEL condition_expr and the clauses JSON to
// persist. When cond is set, it is validated against the label's fields and
// compiled (type-enforced builder path); otherwise rawExpr is used verbatim
// (advanced raw-CEL path) and no clauses are stored.
func (c *Command) resolveCondition(ctx context.Context, labelID, rawExpr string, cond *domain.RuleCondition) (string, []byte, error) {
	if cond == nil {
		return rawExpr, nil, nil
	}
	fields, err := c.repo.ListRuleLabelFields(ctx, labelID)
	if err != nil {
		return "", nil, err
	}
	fm := make(map[string]domain.RuleLabelField, len(fields))
	for _, f := range fields {
		fm[f.Key] = f
	}
	expr, err := cond.ValidateAndCompile(fm)
	if err != nil {
		return "", nil, err
	}
	clauses, err := cond.JSON()
	if err != nil {
		return "", nil, err
	}
	return expr, clauses, nil
}

type Query struct {
	db     database.DB
	q      ruledb.Querier
	engine *ruleEngine
}

func NewQuery(db database.DB, q ruledb.Querier) *Query {
	return &Query{db: db, q: q, engine: newRuleEngine()}
}

func (q *Query) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return q.db
}

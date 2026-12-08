package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

func (r *apiKeyRepository) GetEnterpriseUsage(ctx context.Context, ownerID int64, filter service.EnterpriseUsageFilter) (*service.EnterpriseUsagePage, error) {
	// The summary and detail rows must reflect the same settled charges.
	tx, err := r.client.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	query := tx.Client()
	page := &service.EnterpriseUsagePage{Totals: []service.EnterpriseMemberUsage{}}
	const ownedEnterprise = `SELECT e.id, e.name FROM enterprises e JOIN users u ON u.id = e.owner_user_id
		WHERE e.owner_user_id = $1 AND u.status = 'active' AND u.deleted_at IS NULL`
	var enterpriseID int64
	if err := scanSingleRow(ctx, query, ownedEnterprise, []any{ownerID}, &enterpriseID, &page.Name); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, service.ErrEnterpriseAccess
		}
		return nil, err
	}
	// Retain historical members and use the latest membership for rejoined users.
	const members = `SELECT id, user_id, email, status FROM (
		SELECT DISTINCT ON (m.user_id) m.id, m.user_id, u.email, m.status
		FROM enterprise_members m JOIN users u ON u.id = m.user_id
		WHERE m.enterprise_id = $1 ORDER BY m.user_id, m.id DESC
	) latest ORDER BY lower(email), user_id`
	page.Members, err = readEnterpriseRows(ctx, query, members, []any{enterpriseID}, scanEnterpriseMember)
	if err != nil {
		return nil, err
	}
	const ledger = ` FROM enterprise_usage_charges
		WHERE enterprise_id = $1 AND ($2::bigint[] IS NULL OR actor_user_id = ANY($2))
		AND ($3::timestamptz IS NULL OR created_at >= $3)
		AND ($4::timestamptz IS NULL OR created_at < $4)`
	args := []any{enterpriseID, pq.Array(filter.UserIDs), filter.Start, filter.End}
	const totals = `SELECT COALESCE(actor_user_id, 0), is_demo, count(*), sum(cost_usd),
		COALESCE(sum(tokens), 0), count(*) - count(tokens)` + ledger + `
		GROUP BY GROUPING SETS ((actor_user_id, is_demo), (is_demo)) ORDER BY is_demo, actor_user_id`
	summaries, err := readEnterpriseRows(ctx, query, totals, args, func(rows *sql.Rows, row *service.EnterpriseMemberUsage) error {
		return rows.Scan(&row.UserID, &row.Demo, &row.Requests, &row.Cost, &row.Tokens, &row.UnknownTokenRequests)
	})
	if err != nil {
		return nil, err
	}
	for _, row := range summaries {
		switch {
		case row.UserID != 0:
			page.Totals = append(page.Totals, row)
		case row.Demo:
			page.Demo = row.EnterpriseUsageMetrics
		default:
			page.Actual = row.EnterpriseUsageMetrics
		}
	}
	page.Total = page.Actual.Requests + page.Demo.Requests
	const charges = `SELECT id, actor_user_id, model, cost_usd, tokens, created_at, is_demo` + ledger + `
		ORDER BY created_at DESC, id DESC LIMIT $5 OFFSET $6`
	page.Charges, err = readEnterpriseRows(ctx, query, charges, append(args, filter.Limit, filter.Offset), scanEnterpriseCharge)
	if err != nil {
		return nil, err
	}
	return page, tx.Commit()
}

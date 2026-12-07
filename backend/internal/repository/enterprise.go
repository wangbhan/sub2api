package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/user"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

const enterprisePublicGroup = `g.status = 'active' AND g.deleted_at IS NULL
    AND g.subscription_type = 'standard' AND NOT g.is_exclusive
    AND g.fallback_group_id IS NULL AND g.fallback_group_id_on_invalid_request IS NULL`

var _ service.EnterpriseRepository = (*apiKeyRepository)(nil)

func (r *apiKeyRepository) CreateEnterprise(ctx context.Context, userID int64, name string) error {
	const query = `WITH new_enterprise AS (
		INSERT INTO enterprises (owner_user_id, name)
		SELECT id, $2 FROM users WHERE id = $1 AND status = 'active' AND deleted_at IS NULL
		ON CONFLICT (owner_user_id) DO NOTHING RETURNING id
	)
	INSERT INTO enterprise_members (enterprise_id, user_id, status)
	SELECT id, $1, 'active' FROM new_enterprise`
	result, err := r.sql.ExecContext(ctx, query, userID, name)
	return requireEnterpriseRow(result, translatePersistenceError(err, nil, service.ErrEnterpriseMembership), service.ErrEnterpriseMembership)
}

func (r *apiKeyRepository) CreateEnterpriseInvite(ctx context.Context, ownerID int64, email, hash string, expiresAt time.Time) error {
	const query = `INSERT INTO enterprise_invites (token_hash, enterprise_id, email, expires_at)
	SELECT $2, e.id, $3, $4 FROM enterprises e
	JOIN users owner ON owner.id = e.owner_user_id
	WHERE e.owner_user_id = $1 AND owner.deleted_at IS NULL AND owner.status = 'active'`
	result, err := r.sql.ExecContext(ctx, query, ownerID, hash, email, expiresAt)
	return requireEnterpriseRow(result, err, service.ErrEnterpriseAccess)
}

func (r *apiKeyRepository) AcceptEnterpriseInvite(ctx context.Context, userID int64, hash string) error {
	const query = `WITH invitation AS (
		UPDATE enterprise_invites i SET accepted_at = NOW()
		FROM users u, enterprises e, users owner
		WHERE i.token_hash = $2 AND i.accepted_at IS NULL AND i.expires_at > NOW()
		  AND e.id = i.enterprise_id AND owner.id = e.owner_user_id
		  AND owner.deleted_at IS NULL AND owner.status = 'active'
		  AND u.id = $1 AND u.status = 'active' AND u.deleted_at IS NULL AND lower(btrim(u.email)) = i.email
		RETURNING i.enterprise_id
	)
	INSERT INTO enterprise_members (enterprise_id, user_id, status)
	SELECT enterprise_id, $1, 'active' FROM invitation`
	result, err := r.sql.ExecContext(ctx, query, userID, hash)
	return requireEnterpriseRow(result, translatePersistenceError(err, nil, service.ErrEnterpriseMembership), service.ErrEnterpriseInvite)
}

func (r *apiKeyRepository) SetEnterpriseMemberStatus(ctx context.Context, ownerID, memberID int64, status string) error {
	const query = `UPDATE enterprise_members m SET status = $3
	FROM enterprises e WHERE m.enterprise_id = e.id AND e.owner_user_id = $1
	AND m.id = $2 AND m.user_id <> $1 AND m.status <> 'removed'`
	result, err := r.sql.ExecContext(ctx, query, ownerID, memberID, status)
	return requireEnterpriseRow(result, err, service.ErrEnterpriseAccess)
}

func (r *apiKeyRepository) SetEnterpriseGroup(ctx context.Context, ownerID, groupID int64, enabled bool) error {
	if !enabled {
		const query = `DELETE FROM enterprise_groups eg USING enterprises e
		WHERE eg.enterprise_id = e.id AND e.owner_user_id = $1 AND eg.group_id = $2`
		result, err := r.sql.ExecContext(ctx, query, ownerID, groupID)
		return requireEnterpriseRow(result, err, service.ErrEnterpriseAccess)
	}
	const query = `INSERT INTO enterprise_groups (enterprise_id, group_id)
	SELECT e.id, g.id FROM enterprises e CROSS JOIN groups g
	WHERE e.owner_user_id = $1 AND g.id = $2 AND ` + enterprisePublicGroup + `
	ON CONFLICT (enterprise_id, group_id) DO UPDATE SET group_id = EXCLUDED.group_id`
	result, err := r.sql.ExecContext(ctx, query, ownerID, groupID)
	return requireEnterpriseRow(result, err, service.ErrEnterpriseAccess)
}

func (r *apiKeyRepository) linkEnterpriseKey(ctx context.Context, exec sqlQueryExecutor, key *service.APIKey) error {
	const query = `INSERT INTO enterprise_api_keys (api_key_id, enterprise_id, member_id, user_id)
	SELECT $1, e.id, m.id, m.user_id FROM enterprise_members m
	JOIN enterprises e ON e.id = m.enterprise_id
	JOIN enterprise_groups eg ON eg.enterprise_id = e.id AND eg.group_id = $3
	JOIN groups g ON g.id = eg.group_id
	JOIN users owner ON owner.id = e.owner_user_id
	JOIN users member ON member.id = m.user_id
	WHERE m.user_id = $2 AND m.status = 'active' AND owner.status = 'active' AND owner.deleted_at IS NULL
	AND member.status = 'active' AND member.deleted_at IS NULL AND ` + enterprisePublicGroup
	result, err := exec.ExecContext(ctx, query, key.ID, key.UserID, key.GroupID)
	return requireEnterpriseRow(result, err, service.ErrEnterpriseAccess)
}

func (r *apiKeyRepository) ResolveEnterprisePayer(ctx context.Context, key *service.APIKey) (*service.User, error) {
	if key.GroupID == nil || key.Group == nil || key.Group.IsSubscriptionType() ||
		key.Group.FallbackGroupID != nil || key.Group.FallbackGroupIDOnInvalidRequest != nil {
		return nil, service.ErrEnterpriseAccess
	}
	const query = `SELECT e.id, e.owner_user_id FROM enterprise_api_keys ek
	JOIN enterprises e ON e.id = ek.enterprise_id
	JOIN enterprise_members m ON m.id = ek.member_id
	JOIN users owner ON owner.id = e.owner_user_id
	JOIN users member ON member.id = m.user_id
	JOIN api_keys k ON k.id = ek.api_key_id AND k.user_id = ek.user_id
	JOIN enterprise_groups eg ON eg.enterprise_id = e.id AND eg.group_id = k.group_id
	JOIN groups g ON g.id = eg.group_id
	WHERE ek.api_key_id = $1 AND ek.user_id = $2 AND k.group_id = $3
	AND k.status = $4 AND k.deleted_at IS NULL AND m.status = 'active'
	AND member.status = 'active' AND member.deleted_at IS NULL
	AND owner.status = 'active' AND owner.deleted_at IS NULL AND ` + enterprisePublicGroup
	var enterpriseID, ownerID int64
	err := scanSingleRow(ctx, r.sql, query, []any{key.ID, key.UserID, *key.GroupID, key.Status}, &enterpriseID, &ownerID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrEnterpriseAccess
	}
	if err != nil {
		return nil, err
	}
	owner, err := r.client.User.Query().Where(user.IDEQ(ownerID), user.StatusEQ(service.StatusActive)).Select(
		user.FieldID, user.FieldStatus, user.FieldBalance, user.FieldEmail, user.FieldUsername,
		user.FieldBalanceNotifyEnabled, user.FieldBalanceNotifyThresholdType, user.FieldBalanceNotifyThreshold,
		user.FieldBalanceNotifyExtraEmails, user.FieldTotalRecharged,
	).Only(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil, service.ErrEnterpriseAccess
		}
		return nil, err
	}
	payer := userEntityToService(owner)
	if !payer.IsActive() {
		return nil, service.ErrEnterpriseAccess
	}
	key.EnterpriseID = enterpriseID
	return payer, nil
}

func (r *apiKeyRepository) GetEnterpriseDashboard(ctx context.Context, userID, before int64) (*service.EnterpriseDashboard, error) {
	// A charge can settle between queries, so read the balance and ledger from one snapshot.
	tx, err := r.client.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	query := tx.Client()

	dashboard := &service.EnterpriseDashboard{
		Members: []service.EnterpriseMember{}, Groups: []service.EnterpriseGroup{},
		Totals: []service.EnterpriseUsageTotal{}, Charges: []service.EnterpriseCharge{},
	}
	const overview = `SELECT e.id, e.owner_user_id, e.name, m.status, CASE WHEN e.owner_user_id = $1 THEN owner.balance END
	FROM enterprise_members m JOIN enterprises e ON e.id = m.enterprise_id
	JOIN users owner ON owner.id = e.owner_user_id
	WHERE m.user_id = $1 AND m.status <> 'removed' AND owner.deleted_at IS NULL AND owner.status = 'active'`
	info := &service.EnterpriseInfo{}
	if err := scanSingleRow(ctx, query, overview, []any{userID}, &info.ID, &info.OwnerUserID, &info.Name, &info.Status, &info.Balance); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return dashboard, tx.Commit()
		}
		return nil, err
	}
	info.IsOwner = info.OwnerUserID == userID
	dashboard.Enterprise = info
	if info.IsOwner {
		const members = `SELECT m.id, m.user_id, u.email, m.status FROM enterprise_members m JOIN users u ON u.id = m.user_id
		WHERE m.enterprise_id = $1 ORDER BY m.id`
		dashboard.Members, err = readEnterpriseRows(ctx, query, members, []any{info.ID}, func(rows *sql.Rows, entry *service.EnterpriseMember) error {
			return rows.Scan(&entry.ID, &entry.UserID, &entry.Email, &entry.Status)
		})
		if err != nil {
			return nil, err
		}
	}
	if info.Status == service.StatusActive {
		const groups = `SELECT g.id, g.name, g.platform, eg.group_id IS NOT NULL, (` + enterprisePublicGroup + `) FROM groups g
		LEFT JOIN enterprise_groups eg ON eg.group_id = g.id AND eg.enterprise_id = $1
		WHERE (` + enterprisePublicGroup + ` OR ($2 AND eg.group_id IS NOT NULL)) AND ($2 OR eg.group_id IS NOT NULL) ORDER BY g.sort_order, g.id`
		dashboard.Groups, err = readEnterpriseRows(ctx, query, groups, []any{info.ID, info.IsOwner}, func(rows *sql.Rows, entry *service.EnterpriseGroup) error {
			return rows.Scan(&entry.ID, &entry.Name, &entry.Platform, &entry.Enabled, &entry.Eligible)
		})
		if err != nil {
			return nil, err
		}
	}
	const totals = `SELECT actor_user_id, count(*), sum(cost_usd) FROM enterprise_usage_charges
	WHERE enterprise_id = $1 AND ($2 OR actor_user_id = $3) GROUP BY actor_user_id ORDER BY actor_user_id`
	dashboard.Totals, err = readEnterpriseRows(ctx, query, totals, []any{info.ID, info.IsOwner, userID}, func(rows *sql.Rows, entry *service.EnterpriseUsageTotal) error {
		return rows.Scan(&entry.UserID, &entry.Requests, &entry.Cost)
	})
	if err != nil {
		return nil, err
	}
	const charges = `SELECT id, actor_user_id, model, cost_usd, created_at FROM enterprise_usage_charges
	WHERE enterprise_id = $1 AND ($2 OR actor_user_id = $3) AND ($4::bigint = 0 OR id < $4) ORDER BY id DESC LIMIT 50`
	dashboard.Charges, err = readEnterpriseRows(ctx, query, charges, []any{info.ID, info.IsOwner, userID, before}, func(rows *sql.Rows, entry *service.EnterpriseCharge) error {
		return rows.Scan(&entry.ID, &entry.UserID, &entry.Model, &entry.Cost, &entry.CreatedAt)
	})
	if err != nil {
		return nil, err
	}
	return dashboard, tx.Commit()
}

func requireEnterpriseRow(result sql.Result, err, empty error) error {
	if err != nil {
		return err
	}
	changed, err := result.RowsAffected()
	if err == nil && changed == 0 {
		return empty
	}
	return err
}

func readEnterpriseRows[Entry any](ctx context.Context, exec sqlQueryExecutor, query string, args []any, scan func(*sql.Rows, *Entry) error) ([]Entry, error) {
	rows, err := exec.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []Entry{}
	for rows.Next() {
		var entry Entry
		if err := scan(rows, &entry); err != nil {
			return nil, err
		}
		result = append(result, entry)
	}
	return result, rows.Err()
}

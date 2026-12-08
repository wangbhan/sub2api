package repository

import (
	"context"
	"database/sql"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/DATA-DOG/go-sqlmock"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestEnterpriseUsageMemberIsScopedToTheirOwnCharges(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	defer func() { _ = client.Close() }()
	repo := &apiKeyRepository{client: client}

	mock.ExpectBegin()
	mock.ExpectQuery(`FROM enterprises e .*EXISTS .*enterprise_members`).WithArgs(int64(3)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "is_owner"}).AddRow(1, "Team", false))
	mock.ExpectQuery(`GROUP BY GROUPING SETS`).WithArgs(int64(1), "{3}", nil, nil).
		WillReturnRows(sqlmock.NewRows([]string{"user_id", "count", "cost", "tokens", "unknown"}).AddRow(3, 1, 0.25, 42, 0).AddRow(0, 1, 0.25, 42, 0))
	mock.ExpectQuery(`ORDER BY created_at DESC, id DESC`).WithArgs(int64(1), "{3}", nil, nil, 10, 0).
		WillReturnRows(sqlmock.NewRows([]string{"id", "actor_user_id", "model", "cost_usd", "tokens", "created_at"}))
	mock.ExpectQuery(`WITH filtered AS`).WithArgs(int64(1), "{3}", nil, nil, "UTC", "day", "YYYY-MM-DD").
		WillReturnRows(sqlmock.NewRows([]string{"dimension", "label", "group_id", "requests", "tokens", "cost"}))
	mock.ExpectCommit()

	view, err := repo.GetEnterpriseUsage(context.Background(), 3, service.EnterpriseUsageFilter{UserIDs: []int64{1, 4}, Limit: 10})
	require.NoError(t, err)
	require.Empty(t, view.Members)
	require.Len(t, view.Totals, 1)
	require.EqualValues(t, 3, view.Totals[0].UserID)
	require.Equal(t, 0.25, view.Actual.Cost)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestEnterpriseUsageDeniesViewerWithoutActiveMembership(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	defer func() { _ = client.Close() }()
	repo := &apiKeyRepository{client: client}

	mock.ExpectBegin()
	mock.ExpectQuery(`enterprise_members m .*m.status = 'active'`).WithArgs(int64(4)).WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()

	view, err := repo.GetEnterpriseUsage(context.Background(), 4, service.EnterpriseUsageFilter{UserIDs: []int64{3}, Limit: 10})
	require.ErrorIs(t, err, service.ErrEnterpriseAccess)
	require.Nil(t, view)
	require.NoError(t, mock.ExpectationsWereMet())
}

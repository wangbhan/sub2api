package repository

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/stretchr/testify/require"
)

func TestOwnedKeyUsageFiltersApplyBeforeAggregationAndPagination(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	repo := &usageLogRepository{sql: db}
	ctx := context.Background()
	start := time.Date(2026, time.December, 8, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 0, 1)
	filter := UsageLogFilters{UserID: 3, OwnedKeyOnly: true}
	condition := regexp.QuoteMeta("usage_key.id = usage_logs.api_key_id AND usage_key.user_id = usage_logs.user_id")
	groupCondition := regexp.QuoteMeta("usage_key.id = ul.api_key_id AND usage_key.user_id = ul.user_id")
	stop := errors.New("scoped query matched")

	mock.ExpectQuery("SELECT COUNT.*" + condition).WithArgs(int64(3)).WillReturnError(stop)
	_, _, err = repo.ListWithFilters(ctx, pagination.PaginationParams{Page: 1, PageSize: 20}, filter)
	require.ErrorIs(t, err, stop)

	mock.ExpectQuery("WITH scoped AS.*" + condition).WithArgs(int64(3)).WillReturnError(stop)
	_, err = repo.GetStatsWithFilters(ctx, filter)
	require.ErrorIs(t, err, stop)

	mock.ExpectQuery(condition + ".*GROUP BY date").WithArgs(start, end, int64(3)).WillReturnError(stop)
	_, err = repo.GetUsageTrendWithUsageFilters(ctx, start, end, "day", filter)
	require.ErrorIs(t, err, stop)

	mock.ExpectQuery(condition + ".*GROUP BY").WithArgs(start, end, int64(3)).WillReturnError(stop)
	_, err = repo.GetModelStatsWithUsageFiltersBySource(ctx, start, end, filter, "requested")
	require.ErrorIs(t, err, stop)

	mock.ExpectQuery(groupCondition + ".*GROUP BY").WithArgs(start, end, int64(3)).WillReturnError(stop)
	_, err = repo.GetGroupStatsWithUsageFilters(ctx, start, end, filter)
	require.ErrorIs(t, err, stop)

	mock.ExpectQuery(regexp.QuoteMeta("id = $1 AND user_id = $2") + ".*" + condition).
		WithArgs(int64(12), int64(3)).WillReturnError(stop)
	_, err = repo.GetOwnedUsageLog(ctx, 12, 3)
	require.ErrorIs(t, err, stop)

	require.NoError(t, mock.ExpectationsWereMet())
}

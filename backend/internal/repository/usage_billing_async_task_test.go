package repository

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestUsageBillingRepository_ReserveAsyncTaskBalance(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		require.NoError(t, err)
		defer func() { _ = db.Close() }()

		repo := NewAsyncTaskBillingRepository(db)
		fp := buildAsyncTaskBalanceFingerprint("hold", 10, 5.25, 0)

		mock.ExpectBegin()
		mock.ExpectQuery(`INSERT INTO usage_billing_dedup`).
			WithArgs(service.AsyncTaskHoldRequestID("vid_1"), int64(0), fp).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(1)))
		mock.ExpectQuery(`SELECT request_fingerprint\s+FROM usage_billing_dedup_archive`).
			WithArgs(service.AsyncTaskHoldRequestID("vid_1"), int64(0)).
			WillReturnError(sql.ErrNoRows)
		mock.ExpectQuery(`UPDATE users\s+SET balance = balance - \$1,\s+frozen_balance = COALESCE\(frozen_balance, 0\) \+ \$1`).
			WithArgs(5.25, int64(10)).
			WillReturnRows(sqlmock.NewRows([]string{"balance", "frozen_balance"}).AddRow(94.75, 5.25))
		mock.ExpectCommit()

		res, err := repo.ReserveAsyncTaskBalance(ctx, 10, 5.25, "vid_1")
		require.NoError(t, err)
		require.True(t, res.Applied)
		require.NotNil(t, res.NewBalance)
		require.InDelta(t, 94.75, *res.NewBalance, 1e-8)
		require.InDelta(t, 5.25, *res.FrozenBalance, 1e-8)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("insufficient_balance_rolls_back", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		require.NoError(t, err)
		defer func() { _ = db.Close() }()

		repo := NewAsyncTaskBillingRepository(db)
		fp := buildAsyncTaskBalanceFingerprint("hold", 10, 50.0, 0)

		mock.ExpectBegin()
		mock.ExpectQuery(`INSERT INTO usage_billing_dedup`).
			WithArgs(service.AsyncTaskHoldRequestID("vid_low"), int64(0), fp).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(2)))
		mock.ExpectQuery(`SELECT request_fingerprint\s+FROM usage_billing_dedup_archive`).
			WithArgs(service.AsyncTaskHoldRequestID("vid_low"), int64(0)).
			WillReturnError(sql.ErrNoRows)
		mock.ExpectQuery(`UPDATE users\s+SET balance = balance - \$1`).
			WithArgs(50.0, int64(10)).
			WillReturnError(sql.ErrNoRows)
		mock.ExpectQuery(`SELECT 1\s+FROM users`).
			WithArgs(int64(10)).
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(1))
		mock.ExpectRollback()

		_, err = repo.ReserveAsyncTaskBalance(ctx, 10, 50.0, "vid_low")
		require.ErrorIs(t, err, service.ErrInsufficientBalance)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("idempotent_duplicate", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		require.NoError(t, err)
		defer func() { _ = db.Close() }()

		repo := NewAsyncTaskBillingRepository(db)
		fp := buildAsyncTaskBalanceFingerprint("hold", 10, 5.25, 0)

		mock.ExpectBegin()
		mock.ExpectQuery(`INSERT INTO usage_billing_dedup`).
			WithArgs(service.AsyncTaskHoldRequestID("vid_dup"), int64(0), fp).
			WillReturnError(sql.ErrNoRows)
		mock.ExpectQuery(`SELECT request_fingerprint\s+FROM usage_billing_dedup\s+WHERE`).
			WithArgs(service.AsyncTaskHoldRequestID("vid_dup"), int64(0)).
			WillReturnRows(sqlmock.NewRows([]string{"request_fingerprint"}).AddRow(fp))
		mock.ExpectRollback()

		res, err := repo.ReserveAsyncTaskBalance(ctx, 10, 5.25, "vid_dup")
		require.NoError(t, err)
		require.False(t, res.Applied)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestUsageBillingRepository_SettleAsyncTaskBalance(t *testing.T) {
	ctx := context.Background()

	t.Run("refund_difference_when_actual_less_than_hold", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		require.NoError(t, err)
		defer func() { _ = db.Close() }()

		repo := NewAsyncTaskBillingRepository(db)
		fp := buildAsyncTaskBalanceFingerprint("settle", 10, 5.0, 3.2)

		mock.ExpectBegin()
		mock.ExpectQuery(`INSERT INTO usage_billing_dedup`).
			WithArgs(service.AsyncTaskSettleRequestID("vid_2"), int64(0), fp).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(3)))
		mock.ExpectQuery(`SELECT request_fingerprint\s+FROM usage_billing_dedup_archive`).
			WithArgs(service.AsyncTaskSettleRequestID("vid_2"), int64(0)).
			WillReturnError(sql.ErrNoRows)
		// 检查是否已 release（未 release）
		mock.ExpectQuery(`SELECT 1\s+FROM usage_billing_dedup\s+WHERE`).
			WithArgs(service.AsyncTaskReleaseRequestID("vid_2"), int64(0)).
			WillReturnError(sql.ErrNoRows)
		mock.ExpectQuery(`SELECT 1\s+FROM usage_billing_dedup_archive\s+WHERE`).
			WithArgs(service.AsyncTaskReleaseRequestID("vid_2"), int64(0)).
			WillReturnError(sql.ErrNoRows)
		// 检查 hold 确实存在
		mock.ExpectQuery(`SELECT 1\s+FROM usage_billing_dedup\s+WHERE`).
			WithArgs(service.AsyncTaskHoldRequestID("vid_2"), int64(0)).
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(1))
		// 退差额 1.8，解冻 5.0
		mock.ExpectQuery(`UPDATE users\s+SET balance = balance \+ \$1,\s+frozen_balance = COALESCE\(frozen_balance, 0\) - \$2`).
			WithArgs(1.8, 5.0, int64(10)).
			WillReturnRows(sqlmock.NewRows([]string{"balance", "frozen_balance"}).AddRow(96.8, 0.0))
		mock.ExpectCommit()

		res, err := repo.SettleAsyncTaskBalance(ctx, 10, 5.0, 3.2, "vid_2")
		require.NoError(t, err)
		require.True(t, res.Applied)
		require.False(t, res.BalanceOverdrafted)
		require.InDelta(t, 96.8, *res.NewBalance, 1e-8)
		require.InDelta(t, 0.0, *res.FrozenBalance, 1e-8)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("charge_extra_when_actual_exceeds_hold", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		require.NoError(t, err)
		defer func() { _ = db.Close() }()

		repo := NewAsyncTaskBillingRepository(db)
		fp := buildAsyncTaskBalanceFingerprint("settle", 10, 5.0, 7.5)

		mock.ExpectBegin()
		mock.ExpectQuery(`INSERT INTO usage_billing_dedup`).
			WithArgs(service.AsyncTaskSettleRequestID("vid_3"), int64(0), fp).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(4)))
		mock.ExpectQuery(`SELECT request_fingerprint\s+FROM usage_billing_dedup_archive`).
			WithArgs(service.AsyncTaskSettleRequestID("vid_3"), int64(0)).
			WillReturnError(sql.ErrNoRows)
		mock.ExpectQuery(`SELECT 1\s+FROM usage_billing_dedup\s+WHERE`).
			WithArgs(service.AsyncTaskReleaseRequestID("vid_3"), int64(0)).
			WillReturnError(sql.ErrNoRows)
		mock.ExpectQuery(`SELECT 1\s+FROM usage_billing_dedup_archive\s+WHERE`).
			WithArgs(service.AsyncTaskReleaseRequestID("vid_3"), int64(0)).
			WillReturnError(sql.ErrNoRows)
		mock.ExpectQuery(`SELECT 1\s+FROM usage_billing_dedup\s+WHERE`).
			WithArgs(service.AsyncTaskHoldRequestID("vid_3"), int64(0)).
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(1))
		// 补扣 2.5，解冻 5.0
		mock.ExpectQuery(`UPDATE users\s+SET balance = balance - \$1,\s+frozen_balance = COALESCE\(frozen_balance, 0\) - \$2.*AND balance >= \$1`).
			WithArgs(2.5, 5.0, int64(10)).
			WillReturnRows(sqlmock.NewRows([]string{"balance", "frozen_balance"}).AddRow(92.5, 0.0))
		mock.ExpectCommit()

		res, err := repo.SettleAsyncTaskBalance(ctx, 10, 5.0, 7.5, "vid_3")
		require.NoError(t, err)
		require.True(t, res.Applied)
		require.False(t, res.BalanceOverdrafted)
		require.InDelta(t, 92.5, *res.NewBalance, 1e-8)
		require.InDelta(t, 0.0, *res.FrozenBalance, 1e-8)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("charge_extra_overdraft_fallback_marks_flag", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		require.NoError(t, err)
		defer func() { _ = db.Close() }()

		repo := NewAsyncTaskBillingRepository(db)
		fp := buildAsyncTaskBalanceFingerprint("settle", 10, 5.0, 8.0)

		mock.ExpectBegin()
		mock.ExpectQuery(`INSERT INTO usage_billing_dedup`).
			WithArgs(service.AsyncTaskSettleRequestID("vid_od"), int64(0), fp).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(5)))
		mock.ExpectQuery(`SELECT request_fingerprint\s+FROM usage_billing_dedup_archive`).
			WithArgs(service.AsyncTaskSettleRequestID("vid_od"), int64(0)).
			WillReturnError(sql.ErrNoRows)
		mock.ExpectQuery(`SELECT 1\s+FROM usage_billing_dedup\s+WHERE`).
			WithArgs(service.AsyncTaskReleaseRequestID("vid_od"), int64(0)).
			WillReturnError(sql.ErrNoRows)
		mock.ExpectQuery(`SELECT 1\s+FROM usage_billing_dedup_archive\s+WHERE`).
			WithArgs(service.AsyncTaskReleaseRequestID("vid_od"), int64(0)).
			WillReturnError(sql.ErrNoRows)
		mock.ExpectQuery(`SELECT 1\s+FROM usage_billing_dedup\s+WHERE`).
			WithArgs(service.AsyncTaskHoldRequestID("vid_od"), int64(0)).
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(1))
		// 首次带 balance >= extra 失败
		mock.ExpectQuery(`UPDATE users\s+SET balance = balance - \$1,\s+frozen_balance = COALESCE\(frozen_balance, 0\) - \$2.*AND balance >= \$1`).
			WithArgs(3.0, 5.0, int64(10)).
			WillReturnError(sql.ErrNoRows)
		// 回退为账务透支记账（仍校验 frozen_balance >= hold）
		mock.ExpectQuery(`UPDATE users\s+SET balance = balance - \$1,\s+frozen_balance = COALESCE\(frozen_balance, 0\) - \$2`).
			WithArgs(3.0, 5.0, int64(10)).
			WillReturnRows(sqlmock.NewRows([]string{"balance", "frozen_balance"}).AddRow(-2.0, 0.0))
		mock.ExpectCommit()

		res, err := repo.SettleAsyncTaskBalance(ctx, 10, 5.0, 8.0, "vid_od")
		require.NoError(t, err)
		require.True(t, res.Applied)
		require.True(t, res.BalanceOverdrafted)
		require.InDelta(t, -2.0, *res.NewBalance, 1e-8)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestUsageBillingRepository_ReleaseAsyncTaskBalance(t *testing.T) {
	ctx := context.Background()

	t.Run("success_full_refund", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		require.NoError(t, err)
		defer func() { _ = db.Close() }()

		repo := NewAsyncTaskBillingRepository(db)
		fp := buildAsyncTaskBalanceFingerprint("release", 10, 5.0, 0)

		mock.ExpectBegin()
		mock.ExpectQuery(`INSERT INTO usage_billing_dedup`).
			WithArgs(service.AsyncTaskReleaseRequestID("vid_rel"), int64(0), fp).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(6)))
		mock.ExpectQuery(`SELECT request_fingerprint\s+FROM usage_billing_dedup_archive`).
			WithArgs(service.AsyncTaskReleaseRequestID("vid_rel"), int64(0)).
			WillReturnError(sql.ErrNoRows)
		// 未 settle
		mock.ExpectQuery(`SELECT 1\s+FROM usage_billing_dedup\s+WHERE`).
			WithArgs(service.AsyncTaskSettleRequestID("vid_rel"), int64(0)).
			WillReturnError(sql.ErrNoRows)
		mock.ExpectQuery(`SELECT 1\s+FROM usage_billing_dedup_archive\s+WHERE`).
			WithArgs(service.AsyncTaskSettleRequestID("vid_rel"), int64(0)).
			WillReturnError(sql.ErrNoRows)
		// hold 确实存在
		mock.ExpectQuery(`SELECT 1\s+FROM usage_billing_dedup\s+WHERE`).
			WithArgs(service.AsyncTaskHoldRequestID("vid_rel"), int64(0)).
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(1))
		// 全额退还
		mock.ExpectQuery(`UPDATE users\s+SET balance = balance \+ \$1,\s+frozen_balance = COALESCE\(frozen_balance, 0\) - \$1`).
			WithArgs(5.0, int64(10)).
			WillReturnRows(sqlmock.NewRows([]string{"balance", "frozen_balance"}).AddRow(100.0, 0.0))
		mock.ExpectCommit()

		res, err := repo.ReleaseAsyncTaskBalance(ctx, 10, 5.0, "vid_rel")
		require.NoError(t, err)
		require.True(t, res.Applied)
		require.InDelta(t, 100.0, *res.NewBalance, 1e-8)
		require.InDelta(t, 0.0, *res.FrozenBalance, 1e-8)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("phantom_refund_blocked_when_hold_never_reserved", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		require.NoError(t, err)
		defer func() { _ = db.Close() }()

		repo := NewAsyncTaskBillingRepository(db)
		fp := buildAsyncTaskBalanceFingerprint("release", 10, 5.0, 0)

		mock.ExpectBegin()
		mock.ExpectQuery(`INSERT INTO usage_billing_dedup`).
			WithArgs(service.AsyncTaskReleaseRequestID("vid_phantom"), int64(0), fp).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(7)))
		mock.ExpectQuery(`SELECT request_fingerprint\s+FROM usage_billing_dedup_archive`).
			WithArgs(service.AsyncTaskReleaseRequestID("vid_phantom"), int64(0)).
			WillReturnError(sql.ErrNoRows)
		// 未 settle
		mock.ExpectQuery(`SELECT 1\s+FROM usage_billing_dedup\s+WHERE`).
			WithArgs(service.AsyncTaskSettleRequestID("vid_phantom"), int64(0)).
			WillReturnError(sql.ErrNoRows)
		mock.ExpectQuery(`SELECT 1\s+FROM usage_billing_dedup_archive\s+WHERE`).
			WithArgs(service.AsyncTaskSettleRequestID("vid_phantom"), int64(0)).
			WillReturnError(sql.ErrNoRows)
		// hold 不存在于主表与归档表
		mock.ExpectQuery(`SELECT 1\s+FROM usage_billing_dedup\s+WHERE`).
			WithArgs(service.AsyncTaskHoldRequestID("vid_phantom"), int64(0)).
			WillReturnError(sql.ErrNoRows)
		mock.ExpectQuery(`SELECT 1\s+FROM usage_billing_dedup_archive\s+WHERE`).
			WithArgs(service.AsyncTaskHoldRequestID("vid_phantom"), int64(0)).
			WillReturnError(sql.ErrNoRows)
		mock.ExpectRollback()

		res, err := repo.ReleaseAsyncTaskBalance(ctx, 10, 5.0, "vid_phantom")
		require.NoError(t, err)
		require.False(t, res.Applied)
		require.Nil(t, res.NewBalance)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("release_blocked_after_settle", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		require.NoError(t, err)
		defer func() { _ = db.Close() }()

		repo := NewAsyncTaskBillingRepository(db)
		fp := buildAsyncTaskBalanceFingerprint("release", 10, 5.0, 0)

		mock.ExpectBegin()
		mock.ExpectQuery(`INSERT INTO usage_billing_dedup`).
			WithArgs(service.AsyncTaskReleaseRequestID("vid_done"), int64(0), fp).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(8)))
		mock.ExpectQuery(`SELECT request_fingerprint\s+FROM usage_billing_dedup_archive`).
			WithArgs(service.AsyncTaskReleaseRequestID("vid_done"), int64(0)).
			WillReturnError(sql.ErrNoRows)
		// 已 settle
		mock.ExpectQuery(`SELECT 1\s+FROM usage_billing_dedup\s+WHERE`).
			WithArgs(service.AsyncTaskSettleRequestID("vid_done"), int64(0)).
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(1))
		mock.ExpectRollback()

		_, err = repo.ReleaseAsyncTaskBalance(ctx, 10, 5.0, "vid_done")
		require.ErrorIs(t, err, service.ErrAsyncTaskBillingAlreadySettled)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

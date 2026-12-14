package adminuser

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/evrone/go-clean-template/internal/entity"
	"github.com/evrone/go-clean-template/pkg/postgres"
	"github.com/stretchr/testify/require"
)

// Temporary tables shadow application tables on this single-connection pool.
// No existing application data is read or changed.
func TestListUsersPostgres(t *testing.T) {
	databaseURL := os.Getenv("ADMIN_USERS_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set ADMIN_USERS_TEST_DATABASE_URL to run PostgreSQL entitlement tests")
	}
	pg, err := postgres.New(databaseURL)
	require.NoError(t, err)
	t.Cleanup(pg.Close)
	ctx := t.Context()
	_, err = pg.Pool.Exec(ctx, `
		CREATE TEMP TABLE users (
			id UUID PRIMARY KEY, firebase_uid TEXT, username TEXT, email TEXT, role TEXT,
			avatar_url TEXT, native_language_id INT, target_language_id INT, is_active BOOLEAN,
			premium_until TIMESTAMPTZ, created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);
		CREATE TEMP TABLE user_subscriptions (
			id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY, user_id UUID,
			platform TEXT DEFAULT 'android', product_id TEXT DEFAULT 'premium_monthly',
			status TEXT, starts_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP - INTERVAL '1 month',
			expires_at TIMESTAMPTZ, auto_renew BOOLEAN DEFAULT TRUE,
			last_event_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
			original_transaction_id TEXT DEFAULT 'secret-purchase-token'
		);
		INSERT INTO users (id,username,email,role,is_active,premium_until) VALUES
			('00000000-0000-0000-0000-000000000001','free','free@example.com','user',TRUE,NULL),
			('00000000-0000-0000-0000-000000000002','premium','premium@example.com','user',TRUE,NULL),
			('00000000-0000-0000-0000-000000000003','grace','grace@example.com','user',TRUE,NULL),
			('00000000-0000-0000-0000-000000000004','stale','stale@example.com','user',TRUE,CURRENT_TIMESTAMP + INTERVAL '1 year'),
			('00000000-0000-0000-0000-000000000005','cancelled','cancelled@example.com','admin',FALSE,NULL);
		INSERT INTO user_subscriptions (user_id,status,expires_at,auto_renew) VALUES
			('00000000-0000-0000-0000-000000000002','active',CURRENT_TIMESTAMP + INTERVAL '10 days',FALSE),
			('00000000-0000-0000-0000-000000000003','in_grace_period',CURRENT_TIMESTAMP + INTERVAL '1 day',TRUE),
			('00000000-0000-0000-0000-000000000004','active',CURRENT_TIMESTAMP - INTERVAL '1 day',TRUE),
			('00000000-0000-0000-0000-000000000005','cancelled',CURRENT_TIMESTAMP + INTERVAL '5 days',FALSE);
		-- A newer non-entitled history row must not hide a valid entitlement.
		INSERT INTO user_subscriptions (user_id,status,expires_at,last_event_at) VALUES
			('00000000-0000-0000-0000-000000000002','expired',CURRENT_TIMESTAMP - INTERVAL '1 day',CURRENT_TIMESTAMP + INTERVAL '1 hour');
	`)
	require.NoError(t, err)
	repository := New(pg)
	result, err := repository.ListUsers(ctx, entity.UserFilter{Limit: 20})
	require.NoError(t, err)
	require.Equal(t, 5, result.Total)
	require.Len(t, result.Items, 5)
	byName := make(map[string]entity.AdminUser)
	for _, item := range result.Items {
		byName[item.Username] = item
	}
	require.Nil(t, byName["free"].IAP.Subscription)
	require.False(t, byName["free"].IAP.IsPremium)
	require.True(t, byName["premium"].IAP.IsPremium)
	require.False(t, byName["premium"].IAP.Subscription.AutoRenew)
	require.Equal(t, entity.SubscriptionActive, byName["premium"].IAP.Subscription.Status)
	require.NotNil(t, byName["premium"].PremiumUntil)
	require.True(t, byName["grace"].IAP.IsPremium)
	require.False(t, byName["stale"].IAP.IsPremium)
	require.Nil(t, byName["stale"].PremiumUntil)
	require.False(t, byName["cancelled"].IAP.IsPremium)
	encoded, err := json.Marshal(result)
	require.NoError(t, err)
	require.NotContains(t, string(encoded), "secret-purchase-token")
	require.NotContains(t, string(encoded), "originalTransactionId")

	for _, premium := range []bool{true, false} {
		filtered, queryErr := repository.ListUsers(ctx, entity.UserFilter{Limit: 20, IsPremium: &premium})
		require.NoError(t, queryErr)
		expected := 3
		if premium {
			expected = 2
		}
		require.Equal(t, expected, filtered.Total)
		for _, item := range filtered.Items {
			require.Equal(t, premium, item.IAP.IsPremium)
		}
	}
	page, err := repository.ListUsers(ctx, entity.UserFilter{Limit: 2, Offset: 2})
	require.NoError(t, err)
	require.Equal(t, 5, page.Total)
	require.Len(t, page.Items, 2)
	require.Equal(t, "grace", page.Items[0].Username)
	page, err = repository.ListUsers(ctx, entity.UserFilter{Limit: 20, Offset: 100})
	require.NoError(t, err)
	require.Equal(t, 5, page.Total)
	require.Empty(t, page.Items)
	require.NotNil(t, page.Items)
	active := false
	filtered, err := repository.ListUsers(ctx, entity.UserFilter{Limit: 20, Search: "CANCELLED@", Role: "admin", IsActive: &active})
	require.NoError(t, err)
	require.Equal(t, 1, filtered.Total)
	require.Equal(t, "cancelled", filtered.Items[0].Username)
	filtered, err = repository.ListUsers(ctx, entity.UserFilter{Limit: 20, Search: "missing"})
	require.NoError(t, err)
	require.Zero(t, filtered.Total)
	require.Empty(t, filtered.Items)
}

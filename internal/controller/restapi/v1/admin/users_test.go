package admin

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/evrone/go-clean-template/internal/entity"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
)

type recordingAdminUsers struct {
	adminUsersStub
	filter entity.UserFilter
}

func (stub *recordingAdminUsers) ListUsers(_ context.Context, filter entity.UserFilter) (entity.UserList, error) {
	stub.filter = filter
	until := time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC)
	return entity.UserList{Total: 1, Items: []entity.AdminUser{{
		User: entity.User{ID: "user-id", FirebaseUID: "private-firebase-uid", Email: "user@example.com"},
		IAP: entity.AdminUserIAP{IsPremium: true, PremiumUntil: &until,
			Subscription: &entity.AdminSubscription{
				ID: 1, ProductID: "premium_monthly", Platform: entity.PlatformAndroid,
				Status: entity.SubscriptionActive, ExpiresAt: until, AutoRenew: false,
			}},
	}}}, nil
}

func TestAdminUserListPassesFiltersAndReturnsIAP(t *testing.T) {
	t.Parallel()
	stub := &recordingAdminUsers{}
	ctrl := &controller{adminUsers: stub, log: loggerStub{}}
	app := fiber.New()
	app.Get("/users", ctrl.listUsers)
	response := performAdminRequest(t, app, http.MethodGet,
		"/users?search=learner&role=user&is_active=false&is_premium=true&limit=50&offset=100", "", nil)
	defer response.Body.Close()
	require.Equal(t, http.StatusOK, response.StatusCode)
	require.Equal(t, "learner", stub.filter.Search)
	require.Equal(t, "user", stub.filter.Role)
	require.NotNil(t, stub.filter.IsActive)
	require.False(t, *stub.filter.IsActive)
	require.NotNil(t, stub.filter.IsPremium)
	require.True(t, *stub.filter.IsPremium)
	require.Equal(t, 50, stub.filter.Limit)
	require.Equal(t, 100, stub.filter.Offset)
	var body map[string]any
	require.NoError(t, json.NewDecoder(response.Body).Decode(&body))
	item := body["items"].([]any)[0].(map[string]any)
	iap := item["iap"].(map[string]any)
	require.Equal(t, true, iap["isPremium"])
	require.Equal(t, "premium_monthly", iap["subscription"].(map[string]any)["productId"])
	require.NotContains(t, item, "firebase_uid")
	require.NotContains(t, item, "FirebaseUID")
}

func TestAdminUserListRequiresAdministrator(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name, role, token string
		status            int
	}{
		{name: "missing token", role: entity.RoleAdmin, status: http.StatusUnauthorized},
		{name: "invalid token", role: entity.RoleAdmin, token: "invalid", status: http.StatusUnauthorized},
		{name: "ordinary user", role: entity.RoleUser, token: "valid-admin-token", status: http.StatusForbidden},
		{name: "administrator", role: entity.RoleAdmin, token: "valid-admin-token", status: http.StatusOK},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			response := performAdminRequest(t, adminTestApp(test.role), http.MethodGet,
				"/v1/admin/users", test.token, nil)
			defer response.Body.Close()
			require.Equal(t, test.status, response.StatusCode)
		})
	}
}

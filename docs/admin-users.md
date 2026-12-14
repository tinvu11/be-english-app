# Admin users and IAP

`GET /v1/admin/users` requires a Firebase Bearer token for an active administrator.
The existing user-list endpoint now includes an `iap` object per user. Existing
user fields and the `items` / `total` pagination envelope are retained.

## Query parameters

| Parameter | Values | Default |
| --- | --- | --- |
| `search` | Email or username substring, up to 255 bytes | Empty |
| `role` | `user`, `admin` | All |
| `is_active` | `true`, `false` | All |
| `is_premium` | `true`, `false` | All |
| `limit` | 1–100 | 20 |
| `offset` | Non-negative integer | 0 |

For example: `/v1/admin/users?is_premium=true&limit=20&offset=0`.

```json
{
  "items": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "username": "learner",
      "email": "learner@example.com",
      "role": "user",
      "isActive": true,
      "premiumUntil": "2027-01-01T00:00:00Z",
      "created_at": "2026-12-01T00:00:00Z",
      "updated_at": "2026-12-14T00:00:00Z",
      "iap": {
        "isPremium": true,
        "premiumUntil": "2027-01-01T00:00:00Z",
        "subscription": {
          "id": 123,
          "platform": "android",
          "productId": "premium_monthly",
          "status": "active",
          "startsAt": "2026-12-01T00:00:00Z",
          "expiresAt": "2027-01-01T00:00:00Z",
          "autoRenew": false,
          "updatedAt": "2026-12-14T00:00:00Z"
        }
      }
    }
  ],
  "total": 1
}
```

- Every user is included, even without purchases (`isPremium: false`,
  `subscription: null`, with no `premiumUntil`).
- Premium requires `active` or `in_grace_period` and `expires_at` in the future,
  matching the client IAP status logic. The cached `users.premium_until` is not
  used to decide entitlement. Both `premiumUntil` fields reflect this decision.
- The selected subscription prioritizes a currently valid entitlement, otherwise
  the most recent store event (then the highest subscription ID).
- `autoRenew: false` does not by itself remove remaining Premium access.
- `isActive` describes account access separately from the subscription entitlement.
- Purchase tokens, original transaction identifiers, raw receipts, passwords and
  Firebase UIDs are not returned.
- The endpoint reads the database on every request; it does not refresh purchases
  from Google Play. Verify calls and processed webhooks update the stored state.

## Admin web

In `english_app_admin`, open **User & IAP** in the sidebar or `/users`. The screen
supports debounced email/username search, Premium/account/role filters, page sizes
20/50/100, refresh, and a user detail dialog. Dates display in Vietnam time (UTC+7).

Deploy the updated backend before the updated web app. The existing IAP migration
`20260816000001_create_iap` must already be applied; no new migration is required.

## Verification

```powershell
go test ./internal/usecase/adminuser ./internal/controller/restapi/v1/admin
$env:ADMIN_USERS_TEST_DATABASE_URL = 'postgres://USER@localhost:PORT/TEST_DB?sslmode=disable'
go test -count=1 -v ./internal/repo/persistent/adminuser
```

The PostgreSQL test uses session-local temporary tables on a dedicated pool and
does not read or modify application tables. Prefer a local test database.

From `english_app_admin`:

```powershell
flutter test test/admin_users_test.dart
flutter build web --release
```

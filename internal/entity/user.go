package entity

import "time"

const (
	RoleUser  = "user"
	RoleAdmin = "admin"
)

// User -.
type User struct {
	ID               string     `json:"id"         example:"550e8400-e29b-41d4-a716-446655440000"`
	FirebaseUID      string     `json:"-"`
	Username         string     `json:"username"    example:"johndoe"`
	Email            string     `json:"email"       example:"john@example.com"`
	Role             string     `json:"role"        example:"user"`
	AvatarURL        string     `json:"avatarUrl,omitempty"`
	NativeLanguageID *int       `json:"nativeLanguageId,omitempty"`
	TargetLanguageID *int       `json:"targetLanguageId,omitempty"`
	IsActive         bool       `json:"isActive" example:"true"`
	PremiumUntil     *time.Time `json:"premiumUntil,omitempty"`
	CreatedAt        time.Time  `json:"created_at"  example:"2026-01-01T00:00:00Z"`
	UpdatedAt        time.Time  `json:"updated_at"  example:"2026-01-01T00:00:00Z"`
} // @name entity.User

type UserFilter struct {
	Search    string
	Role      string
	IsActive  *bool
	IsPremium *bool
	Limit     int
	Offset    int
}

type UserList struct {
	Items []AdminUser `json:"items"`
	Total int         `json:"total" example:"100"`
} // @name entity.UserList

// AdminUser adds store entitlement information to the administrator user list.
type AdminUser struct {
	User
	IAP AdminUserIAP `json:"iap"`
} // @name entity.AdminUser

type AdminUserIAP struct {
	IsPremium    bool               `json:"isPremium"`
	PremiumUntil *time.Time         `json:"premiumUntil,omitempty"`
	Subscription *AdminSubscription `json:"subscription"`
} // @name entity.AdminUserIAP

// AdminSubscription intentionally excludes store purchase tokens and receipts.
type AdminSubscription struct {
	ID        int64              `json:"id"`
	Platform  IAPPlatform        `json:"platform"`
	ProductID string             `json:"productId"`
	Status    SubscriptionStatus `json:"status"`
	StartsAt  time.Time          `json:"startsAt"`
	ExpiresAt time.Time          `json:"expiresAt"`
	AutoRenew bool               `json:"autoRenew"`
	UpdatedAt time.Time          `json:"updatedAt"`
} // @name entity.AdminSubscription

// Package adminuser implements administrator-facing PostgreSQL user operations.
package adminuser

import (
	"context"
	"errors"
	"fmt"

	"github.com/evrone/go-clean-template/internal/entity"
	"github.com/evrone/go-clean-template/internal/repo"
	"github.com/evrone/go-clean-template/pkg/postgres"
	"github.com/jackc/pgx/v5"
)

type Repo struct{ *postgres.Postgres }

func New(pg *postgres.Postgres) repo.AdminUserRepo { return newTraced(&Repo{Postgres: pg}) }

const userFilterSQL = ` FROM users u
	WHERE ($1='' OR u.email ILIKE '%' || $1 || '%' OR u.username ILIKE '%' || $1 || '%')
	AND ($2='' OR u.role=$2)
	AND ($3::boolean IS NULL OR u.is_active=$3)
	AND ($4::boolean IS NULL OR $4=EXISTS (
		SELECT 1 FROM user_subscriptions p WHERE p.user_id=u.id
		AND p.status IN ('active','in_grace_period') AND p.expires_at>CURRENT_TIMESTAMP
	))`

func (r *Repo) ListUsers(ctx context.Context, filter entity.UserFilter) (entity.UserList, error) {
	result := entity.UserList{Items: make([]entity.AdminUser, 0)}
	args := []any{filter.Search, filter.Role, filter.IsActive, filter.IsPremium}
	// Count separately so an empty page still returns the correct total.
	if err := r.Pool.QueryRow(ctx, `SELECT COUNT(*)`+userFilterSQL, args...).Scan(&result.Total); err != nil {
		return entity.UserList{}, fmt.Errorf("AdminUserRepo - ListUsers - count: %w", err)
	}

	rows, err := r.Pool.Query(ctx, `WITH page AS (
		SELECT u.*`+userFilterSQL+`
		ORDER BY u.created_at DESC,u.id LIMIT $5 OFFSET $6
	)
	SELECT u.id,COALESCE(u.firebase_uid,''),u.username,u.email,u.role,
		COALESCE(u.avatar_url,''),u.native_language_id,u.target_language_id,u.is_active,u.created_at,u.updated_at,
		COALESCE(s.status IN ('active','in_grace_period') AND s.expires_at>CURRENT_TIMESTAMP,FALSE),
		CASE WHEN s.status IN ('active','in_grace_period') AND s.expires_at>CURRENT_TIMESTAMP THEN s.expires_at END,
		CASE WHEN s.id IS NULL THEN NULL ELSE jsonb_build_object(
			'id',s.id,'platform',s.platform,'productId',s.product_id,'status',s.status,
			'startsAt',s.starts_at,'expiresAt',s.expires_at,'autoRenew',s.auto_renew,'updatedAt',s.updated_at
		) END
	FROM page u
	LEFT JOIN LATERAL (
		SELECT * FROM user_subscriptions WHERE user_id=u.id
		ORDER BY (status IN ('active','in_grace_period') AND expires_at>CURRENT_TIMESTAMP) DESC,
			last_event_at DESC,id DESC LIMIT 1
	) s ON TRUE
	ORDER BY u.created_at DESC,u.id`, append(args, filter.Limit, filter.Offset)...)
	if err != nil {
		return entity.UserList{}, fmt.Errorf("AdminUserRepo - ListUsers: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var user entity.AdminUser
		if err = rows.Scan(&user.ID, &user.FirebaseUID, &user.Username, &user.Email, &user.Role,
			&user.AvatarURL, &user.NativeLanguageID, &user.TargetLanguageID, &user.IsActive,
			&user.CreatedAt, &user.UpdatedAt, &user.IAP.IsPremium, &user.IAP.PremiumUntil,
			&user.IAP.Subscription); err != nil {
			return entity.UserList{}, fmt.Errorf("AdminUserRepo - ListUsers - scan: %w", err)
		}
		user.PremiumUntil = user.IAP.PremiumUntil
		result.Items = append(result.Items, user)
	}
	if err = rows.Err(); err != nil {
		return entity.UserList{}, fmt.Errorf("AdminUserRepo - ListUsers - rows: %w", err)
	}

	return result, nil
}

func (r *Repo) SetUserActive(ctx context.Context, id string, isActive bool) (entity.User, error) {
	return r.updateUser(ctx, `UPDATE users SET is_active=$2,updated_at=CURRENT_TIMESTAMP WHERE id=$1
		RETURNING id,COALESCE(firebase_uid,''),username,email,role,COALESCE(avatar_url,''),
		native_language_id,target_language_id,is_active,created_at,updated_at`, id, isActive)
}

func (r *Repo) SetUserRole(ctx context.Context, id, role string) (entity.User, error) {
	return r.updateUser(ctx, `UPDATE users SET role=$2,updated_at=CURRENT_TIMESTAMP WHERE id=$1
		RETURNING id,COALESCE(firebase_uid,''),username,email,role,COALESCE(avatar_url,''),
		native_language_id,target_language_id,is_active,created_at,updated_at`, id, role)
}

func (r *Repo) updateUser(ctx context.Context, query string, args ...any) (entity.User, error) {
	var user entity.User
	err := r.Pool.QueryRow(ctx, query, args...).Scan(&user.ID, &user.FirebaseUID, &user.Username, &user.Email,
		&user.Role, &user.AvatarURL, &user.NativeLanguageID, &user.TargetLanguageID, &user.IsActive,
		&user.CreatedAt, &user.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return user, entity.ErrUserNotFound
	}
	if err != nil {
		return user, fmt.Errorf("AdminUserRepo - updateUser: %w", err)
	}

	return user, nil
}

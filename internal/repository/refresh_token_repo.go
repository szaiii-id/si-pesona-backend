package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrRefreshTokenReuse = errors.New("refresh token reuse terdeteksi")

type RefreshTokenRepository interface {
	Create(ctx context.Context, token *entity.RefreshToken) error
	FindByHash(ctx context.Context, hash string) (*entity.RefreshToken, error)
	Rotate(ctx context.Context, oldID int64, next *entity.RefreshToken) error
	RevokeByHash(ctx context.Context, hash string) error
	RevokeFamily(ctx context.Context, familyID string) error
	RevokeAllByUser(ctx context.Context, userID int) error
}

type refreshTokenRepository struct {
	db *pgxpool.Pool
}

func NewRefreshTokenRepository(db *pgxpool.Pool) RefreshTokenRepository {
	return &refreshTokenRepository{db: db}
}

func (r *refreshTokenRepository) Create(ctx context.Context, token *entity.RefreshToken) error {
	err := r.db.QueryRow(ctx, `
		INSERT INTO refresh_tokens (user_id, family_id, token_hash, expires_at)
		VALUES ($1, $2::uuid, $3, $4)
		RETURNING id, created_at
	`, token.UserID, token.FamilyID, token.TokenHash, token.ExpiresAt).Scan(&token.ID, &token.CreatedAt)
	if err != nil {
		return fmt.Errorf("gagal menyimpan refresh token: %w", err)
	}
	return nil
}

func (r *refreshTokenRepository) FindByHash(ctx context.Context, hash string) (*entity.RefreshToken, error) {
	var t entity.RefreshToken
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, family_id::text, token_hash, expires_at,
		       revoked_at, replaced_by_id, created_at
		FROM refresh_tokens
		WHERE token_hash = $1
	`, hash).Scan(&t.ID, &t.UserID, &t.FamilyID, &t.TokenHash, &t.ExpiresAt, &t.RevokedAt, &t.ReplacedByID, &t.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// Rotate mencabut token lama dan menyimpan token baru dalam satu transaksi.
// Jika token lama sudah pernah dicabut, seluruh family dicabut dan
// ErrRefreshTokenReuse dikembalikan.
func (r *refreshTokenRepository) Rotate(ctx context.Context, oldID int64, next *entity.RefreshToken) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("gagal mulai transaksi rotasi token: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var revokedAt *time.Time
	var familyID string
	err = tx.QueryRow(ctx, `
		SELECT revoked_at, family_id::text
		FROM refresh_tokens
		WHERE id = $1
		FOR UPDATE
	`, oldID).Scan(&revokedAt, &familyID)
	if err != nil {
		return err
	}
	if revokedAt != nil {
		if _, err := tx.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = NOW() WHERE family_id = $1::uuid AND revoked_at IS NULL`, familyID); err != nil {
			return fmt.Errorf("gagal mencabut family token: %w", err)
		}
		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("gagal commit pencabutan family token: %w", err)
		}
		return ErrRefreshTokenReuse
	}

	next.FamilyID = familyID
	err = tx.QueryRow(ctx, `
		INSERT INTO refresh_tokens (user_id, family_id, token_hash, expires_at)
		VALUES ($1, $2::uuid, $3, $4)
		RETURNING id, family_id::text, created_at
	`, next.UserID, next.FamilyID, next.TokenHash, next.ExpiresAt).Scan(&next.ID, &next.FamilyID, &next.CreatedAt)
	if err != nil {
		return fmt.Errorf("gagal menyimpan refresh token baru: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE refresh_tokens
		SET revoked_at = NOW(), replaced_by_id = $2
		WHERE id = $1
	`, oldID, next.ID); err != nil {
		return fmt.Errorf("gagal mencabut refresh token lama: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("gagal commit rotasi token: %w", err)
	}
	return nil
}

func (r *refreshTokenRepository) RevokeByHash(ctx context.Context, hash string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE refresh_tokens SET revoked_at = NOW()
		WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > NOW()
	`, hash)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("gagal mencabut refresh token: %w", err)
	}
	return nil
}

func (r *refreshTokenRepository) RevokeFamily(ctx context.Context, familyID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE refresh_tokens SET revoked_at = NOW()
		WHERE family_id = $1::uuid AND revoked_at IS NULL
	`, familyID)
	if err != nil {
		return fmt.Errorf("gagal mencabut family refresh token: %w", err)
	}
	return nil
}

func (r *refreshTokenRepository) RevokeAllByUser(ctx context.Context, userID int) error {
	_, err := r.db.Exec(ctx, `
		UPDATE refresh_tokens SET revoked_at = NOW()
		WHERE user_id = $1 AND revoked_at IS NULL
	`, userID)
	if err != nil {
		return fmt.Errorf("gagal mencabut semua refresh token user: %w", err)
	}
	return nil
}

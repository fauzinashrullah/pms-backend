package models

import "time"

type RefreshToken struct {
	ID        int64      `json:"id"`
	UserID    int64      `json:"user_id"`
	TokenHash string     `json:"-"`
	ExpiresAt time.Time  `json:"expires_at"`
	RevokedAt *time.Time `json:"revoked_at"`
	CreatedAt time.Time  `json:"created_at"`
}

func (r *RefreshToken) isExpired() bool {
	return time.Now().After(r.ExpiresAt)
}

func (r *RefreshToken) isRevoked() bool {
	return r.RevokedAt != nil
}

func (r *RefreshToken) IsValid() (string, bool) {
	if r.isExpired() {
		return "refresh token has expired", false
	}
	if r.isRevoked() {
		return "refresh token has been revoked", false
	}
	return "", true
}

package repositories

import (
	"database/sql"
	"pms-be/auth/models"
	"pms-be/shared/errors"
	"time"
)

type AuthRepository struct {
	DB *sql.DB
}

func (r *AuthRepository) CreateUser(user *models.User) *errors.AppError {
	_, err := r.DB.Exec("INSERT INTO users (name, email, password) VALUES ($1, $2, $3)", user.Name, user.Email, user.Password)
	if err != nil {
		return &errors.AppError{
			Code:    errors.CodeInternalServerError,
			Message: "failed to create user",
			Err:     err,
		}
	}
	return nil
}

func (r *AuthRepository) GetUserByEmail(email string) (*models.User, *errors.AppError) {
	row := r.DB.QueryRow("SELECT id, username, email, password FROM users WHERE email = $1", email)

	var user models.User
	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.Password)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, &errors.AppError{
				Code:    errors.CodeNotFound,
				Message: "user not found",
				Err:     err,
			}
		}
		return nil, &errors.AppError{
			Code:    errors.CodeInternalServerError,
			Message: "failed to fetch user",
			Err:     err,
		}
	}

	return &user, nil
}

func (r *AuthRepository) SaveRefreshToken(userID int64, refreshToken string, expiryTime time.Time) *errors.AppError {
	_, err := r.DB.Exec("INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3)", userID, refreshToken, expiryTime)
	if err != nil {
		return &errors.AppError{
			Code:    errors.CodeInternalServerError,
			Message: "failed to save refresh token: " + err.Error(),
			Err:     err,
		}
	}
	return nil
}

func (r *AuthRepository) GetRefreshToken(refreshToken string) (*models.RefreshToken, *errors.AppError) {
	row := r.DB.QueryRow("SELECT id, user_id, token_hash, expires_at FROM refresh_tokens WHERE token_hash = $1 AND expires_at > NOW();", refreshToken)

	var token models.RefreshToken
	err := row.Scan(&token.ID, &token.UserID, &token.TokenHash, &token.ExpiresAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, &errors.AppError{
				Code:    errors.CodeNotFound,
				Message: "refresh token not found: " + err.Error(),
				Err:     err,
			}
		}
		return nil, &errors.AppError{
			Code:    errors.CodeInternalServerError,
			Message: "failed to fetch refresh token",
			Err:     err,
		}
	}

	return &token, nil
}

func (r *AuthRepository) RevokeRefreshToken(tokenID int64) *errors.AppError {
	_, err := r.DB.Exec("UPDATE refresh_tokens SET revoked_at = $1 WHERE id = $2", time.Now(), tokenID)
	if err != nil {
		return &errors.AppError{
			Code:    errors.CodeInternalServerError,
			Message: "failed to revoke refresh token",
			Err:     err,
		}
	}
	return nil
}

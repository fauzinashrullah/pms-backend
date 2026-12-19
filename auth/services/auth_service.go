package services

import (
	"pms-be/auth/models"
	"pms-be/auth/repositories"
	"pms-be/auth/utils"
	"pms-be/shared/errors"
)

type AuthService struct {
	Repository *repositories.AuthRepository
}

// RegisterUser registers a new user by hashing the password and saving the user to the database.
func (s *AuthService) RegisterUser(user *models.User) *errors.AppError {
	hashedPassword, err := utils.HashPassword(user.Password)
	if err != nil {
		return err
	}
	user.Password = hashedPassword
	return s.Repository.CreateUser(user)
}

// LoginUser authenticates a user and returns an access token and a refresh token.
func (s *AuthService) LoginUser(email, password string) (string, string, *errors.AppError) {
	user, err := s.Repository.GetUserByEmail(email)
	if err != nil {
		return "", "", err
	}

	if err := utils.CheckPasswordHash(password, user.Password); err != nil {
		return "", "", err
	}

	accessToken, refreshToken, err := utils.GenerateAllToken(user.ID)
	if err != nil {
		return "", "", err
	}

	hashedRefreshToken := utils.HashRefreshToken(refreshToken)
	expiryTime := utils.GetRefreshTokenExpiryTime()

	if err := s.Repository.SaveRefreshToken(user.ID, hashedRefreshToken, expiryTime); err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

// RefreshAccessToken validates the provided refresh token, generates a new access token, and returns it.
func (s *AuthService) RefreshAccessToken(refreshToken string) (string, string, *errors.AppError) {
	hashedRefreshToken := utils.HashRefreshToken(refreshToken)

	refreshTokenObj, err := s.Repository.GetRefreshToken(hashedRefreshToken)
	if err != nil {
		return "", "", err
	}

	if msg, valid := refreshTokenObj.IsValid(); !valid {
		return "", "", errors.New(errors.CodeUnauthorized, msg)
	}

	if err := s.Repository.RevokeRefreshToken(refreshTokenObj.ID); err != nil {
		return "", "", err
	}

	newAccessToken, newRefreshToken, err := utils.GenerateAllToken(refreshTokenObj.UserID)
	if err != nil {
		return "", "", err
	}

	hashedNewRefreshToken := utils.HashRefreshToken(newRefreshToken)
	expiryTime := utils.GetRefreshTokenExpiryTime()

	if err := s.Repository.SaveRefreshToken(refreshTokenObj.UserID, hashedNewRefreshToken, expiryTime); err != nil {
		return "", "", err
	}

	return newAccessToken, newRefreshToken, nil
}

// LogoutUser revokes the provided refresh token, effectively logging the user out.
func (s *AuthService) LogoutUser(refreshToken string) *errors.AppError {
	hashedRefreshToken := utils.HashRefreshToken(refreshToken)

	refreshTokenObj, err := s.Repository.GetRefreshToken(hashedRefreshToken)
	if err != nil {
		return err
	}

	if msg, valid := refreshTokenObj.IsValid(); !valid {
		return errors.New(errors.CodeUnauthorized, msg)
	}

	return s.Repository.RevokeRefreshToken(refreshTokenObj.ID)
}

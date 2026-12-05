package utils

import (
	"pms-be/shared/errors"

	"golang.org/x/crypto/bcrypt"
)

func HashPassword(password string) (string, *errors.AppError) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", &errors.AppError{
			Code:    errors.CodeInternalServerError,
			Message: "failed to hash password",
			Err:     err,
		}
	}

	return string(hashedPassword), nil
}

func CheckPasswordHash(password, hash string) *errors.AppError {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if err != nil {
		return &errors.AppError{
			Code:    errors.CodeUnauthorized,
			Message: "invalid email or password",
			Err:     err,
		}
	}
	return nil
}

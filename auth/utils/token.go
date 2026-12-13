package utils

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"os"
	"pms-be/shared/errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
)

const (
	AccessTokenDuration  = 15 * time.Minute
	RefreshTokenDuration = 7 * 24 * time.Hour
)

type Claims struct {
	jwt.RegisteredClaims
}



func GenerateAllToken(userID int64) (string, string, *errors.AppError) {

secretKey, err := getSecretKey()
	if err != nil {
		return "", "", err
	}

claims := &Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(userID, 10),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(AccessTokenDuration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	accessToken, error := token.SignedString([]byte(secretKey))
	if error != nil {
		return "", "", errors.New(errors.CodeInternalServerError, "failed to generate access token")
	}

	// Generate Random Bytes for Refresh Token
	randomBytes := make([]byte, 32)

	if _, error := rand.Read(randomBytes); error != nil {
		return "", "", errors.New(errors.CodeInternalServerError, "failed to generate refresh token")
	}

	return accessToken, base64.URLEncoding.EncodeToString(randomBytes), nil
}

func GetRefreshTokenExpiryTime() time.Time {
	return time.Now().Add(RefreshTokenDuration)
}

func HashRefreshToken(refreshToken string) string {
	hashedToken := sha256.Sum256([]byte(refreshToken))
	return hex.EncodeToString(hashedToken[:])
}

func ValidateAccessToken(tokenString string) (int64, *errors.AppError) {
	claims := &Claims{}
	secretKey, err := getSecretKey()
	if err != nil {
		return 0, err
	}

	token, error := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(secretKey), nil
	})

	if error != nil || !token.Valid {
		return 0, errors.New(errors.CodeUnauthorized, "invalid access token")
	}

	userID, error := strconv.ParseInt(claims.Subject, 10, 64)
	if error != nil {
		return 0, errors.New(errors.CodeDatabaseError, "failed to parse user ID")
	}

	return userID, nil
}

func getSecretKey() (string, *errors.AppError) {
	godotenv.Load()
	secretKey := os.Getenv("JWT_SECRET")
	if secretKey == "" {
		return "", errors.New(errors.CodeInternalServerError, "JWT_SECRET environment variable is not set")
	}
	return secretKey, nil
}
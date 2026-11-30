package services

import (
	"log"
	"os"
	"pms-be/auth"
	"pms-be/models"
	"pms-be/repositories"
	"pms-be/utils"

	"github.com/joho/godotenv"
)


type UserService struct {
	Repository *repositories.UserRepository
}

func (s *UserService) GetAllUsers() ([]models.User, error) {
	return s.Repository.GetAllUsers()
}

func (s *UserService) CreateUser(user *models.User) error {
	hashedPassword, err := utils.HashPassword(user.Password)
	if err != nil {
		return err
	}
	user.Password = hashedPassword
	return s.Repository.CreateUser(user)
}

func (s *UserService) AuthenticateUser(email, password string) (string, string) {
	user, err := s.Repository.GetUserByEmail(email)
	if err != nil {
		log.Println("Error fetching user by email:", err)
	}

	if err := utils.CheckPasswordHash(password, user.Password); err != nil {
		log.Println("Error checking password hash:", err)
	}

	if err := godotenv.Load(); err != nil {
		log.Println("Error loading .env file:", err)
	}

	jwtSecret := os.Getenv("JWT_SECRET")

	accessToken, err := auth.GenerateAccessToken(user.ID, jwtSecret)
	if err != nil {
		return "", ""
	}

	refreshToken, err := auth.GenerateRefreshToken(user.ID, jwtSecret)
	if err != nil {
		return "", ""
	}

	return accessToken, refreshToken
}
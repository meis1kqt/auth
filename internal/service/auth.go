package service

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/meis1kqt/auth/internal/models"
	"github.com/meis1kqt/auth/internal/storage/postgres"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	storage *postgres.PostgresStorage
}

func NewAuthService(storage *postgres.PostgresStorage) *AuthService {
	return &AuthService{storage: storage}
}

var (
	ErrUserExists = errors.New("user alredy exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
)





func (s *AuthService)Register(email, password string) error {

	user, err := s.storage.GetUserByEmail(email)

	if err == nil {
		return ErrUserExists
	}

	if err != nil && err != sql.ErrNoRows {
		return err
	}
	


	hashedPassword, hashErr := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

		if hashErr != nil {
			return hashErr
		}
		
		
		createErr := s.storage.CreateUser(&models.User{
			Email: email,
			PasswordHash: string(hashedPassword),
			CreatedAt: time.Now(),
		})
		if createErr != nil {
			return createErr
		}

	return nil
	


}

func (s *AuthService) Login(email, password string) error {

	user , err := s.storage.GetUserByEmail(email)

	if err != nil {
		return ErrInvalidCredentials
	}

	errir := bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	)
	if errir != nil {
		return ErrInvalidCredentials
	} 

	
	return nil

}
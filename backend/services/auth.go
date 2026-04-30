package services

import (
	"backend/models"
	"backend/repository"
	"fmt"
)

type AuthService struct {
	tokenManager *TokenManager
	mailService  *MailService
	authRepo     *repository.AuthRepository
}

func NewAuthService(tokenManager *TokenManager, mailService *MailService, authRepo *repository.AuthRepository) *AuthService {
	return &AuthService{
		tokenManager: tokenManager,
		mailService:  mailService,
		authRepo:     authRepo,
	}
}

// RequestMagicLink generates a token and sends it via email, then saves to database
func (auth *AuthService) RequestMagicLink(email string) error {
	token, record, err := auth.tokenManager.GenerateToken(email)
	if err != nil {
		return err
	}

	// Save record to database
	err = auth.authRepo.SaveTokenRecord(record)
	if err != nil {
		return err
	}

	// Send the magic link email with the generated token
	err = auth.mailService.SendMagicLink(email, token)
	if err != nil {
		return err
	}
	return nil
}

// VerifyMagicLink verifies the token by checking it against the database
func (auth *AuthService) VerifyMagicLink(token string) (bool, *models.TokenRecord, error) {
	// Verify token and get the record from database
	fmt.Println(token, " from auth service")
	record, err := auth.tokenManager.VerifyToken(token, auth.authRepo)
	if err != nil {
		return false, nil, err
	}

	// Update the token record as used
	record.Used = true
	err = auth.authRepo.UpdateTokenRecord(record)
	if err != nil {
		return false, nil, err
	}

	return true, record, nil
}

// ResendMagicLink deletes any existing tokens for the email, creates a new token, saves and sends it
func (auth *AuthService) ResendMagicLink(email string) error {
	// delete previous tokens
	if err := auth.authRepo.DeleteTokenRecordsByEmail(email); err != nil {
		return err
	}

	// generate new token and save
	token, record, err := auth.tokenManager.GenerateToken(email)
	if err != nil {
		return err
	}

	if err := auth.authRepo.SaveTokenRecord(record); err != nil {
		return err
	}

	// send mail
	if err := auth.mailService.SendMagicLink(email, token); err != nil {
		return err
	}

	return nil
}

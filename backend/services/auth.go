package services

import (
	"backend/repository"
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
func (auth *AuthService) VerifyMagicLink(token string) (bool, error) {
	// Verify token and get the record from database
	record, err := auth.tokenManager.VerifyToken(token, auth.authRepo)
	if err != nil {
		return false, err
	}

	// Update the token record as used
	record.Used = true
	err = auth.authRepo.UpdateTokenRecord(record)
	if err != nil {
		return false, err
	}

	return true, nil
}

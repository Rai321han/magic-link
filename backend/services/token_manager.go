package services

import (
	"backend/models"
	"backend/repository"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"time"
)

type TokenManager struct{}

func NewTokenManager() *TokenManager {
	return &TokenManager{}
}

// GenerateToken generates a token for the given email
func (tm *TokenManager) GenerateToken(email string) (string, *models.TokenRecord, error) {
	b := make([]byte, 32)

	if _, err := rand.Read(b); err != nil {
		return "", nil, err
	}

	rawToken := base64.RawStdEncoding.EncodeToString(b)

	hash := sha256.Sum256([]byte(rawToken))

	record := &models.TokenRecord{
		Email:     email,
		Hash:      base64.RawURLEncoding.EncodeToString(hash[:]),
		ExpiresAt: time.Now().Add(15 * time.Minute),
		Used:      false,
	}

	return rawToken, record, nil
}

// VerifyToken verifies the given token by checking it against the database
func (tm *TokenManager) VerifyToken(rawToken string, authRepo *repository.AuthRepository) (*models.TokenRecord, error) {
	// Calculate hash of the provided token
	hash := sha256.Sum256([]byte(rawToken))
	hashStr := base64.RawURLEncoding.EncodeToString(hash[:])

	// Fetch record from database using the hash
	record, err := authRepo.GetTokenRecordByHash(hashStr)
	if err != nil {
		return nil, errors.New("invalid token")
	}

	// Check if token has already been used
	if record.Used {
		return nil, errors.New("token already used")
	}

	// Check if token has expired
	if time.Now().After(record.ExpiresAt) {
		return nil, errors.New("token expired")
	}

	// Constant time compare (defends against timing attacks)
	if subtle.ConstantTimeCompare(
		[]byte(hashStr),
		[]byte(record.Hash),
	) != 1 {
		return nil, errors.New("invalid token")
	}

	return record, nil
}

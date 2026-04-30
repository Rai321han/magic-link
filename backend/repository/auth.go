package repository

import (
	"backend/database"
	"backend/models"
	"errors"
)

type AuthRepository struct{}

const (
	DB_CONNECTION_INITIALIZED_STRING = "database connection not initialized"
)

func NewAuthRepository() *AuthRepository {
	return &AuthRepository{}
}

// GetTokenRecordByHash retrieves a token record from the database using the hash
func (repo *AuthRepository) GetTokenRecordByHash(hash string) (*models.TokenRecord, error) {
	if database.DB == nil {
		return nil, errors.New(DB_CONNECTION_INITIALIZED_STRING)
	}

	record := &models.TokenRecord{}
	err := database.DB.QueryRow(
		"SELECT id, email, hash, expires_at, used, created_at, updated_at FROM token_records WHERE hash = $1",
		hash,
	).Scan(&record.ID, &record.Email, &record.Hash, &record.ExpiresAt, &record.Used, &record.CreatedAt, &record.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return record, nil
}

// SaveTokenRecord saves a token record to the database
func (repo *AuthRepository) SaveTokenRecord(record *models.TokenRecord) error {
	if database.DB == nil {
		return errors.New(DB_CONNECTION_INITIALIZED_STRING)
	}

	err := database.DB.QueryRow(
		"INSERT INTO token_records (email, hash, expires_at, used) VALUES ($1, $2, $3, $4) RETURNING id, created_at, updated_at",
		record.Email, record.Hash, record.ExpiresAt, record.Used,
	).Scan(&record.ID, &record.CreatedAt, &record.UpdatedAt)

	return err
}

// UpdateTokenRecord updates a token record in the database
func (repo *AuthRepository) UpdateTokenRecord(record *models.TokenRecord) error {
	if database.DB == nil {
		return errors.New(DB_CONNECTION_INITIALIZED_STRING)
	}

	_, err := database.DB.Exec(
		"UPDATE token_records SET used = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2",
		record.Used, record.ID,
	)

	return err
}

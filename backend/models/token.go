package models

import "time"

type TokenRecord struct {
	ID        int       `db:"id"`
	Email     string    `db:"email"`
	Hash      string    `db:"hash"`
	ExpiresAt time.Time `db:"expires_at"`
	Used      bool      `db:"used"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

package migrations

import (
	"gorm.io/gorm"
)

func AddExpiresAt(db *gorm.DB) error {
	return db.Exec(`
		ALTER TABLE personal_access_tokens
		ADD COLUMN IF NOT EXISTS expires_at TIMESTAMPTZ NULL
	`).Error
}

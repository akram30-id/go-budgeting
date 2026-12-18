package migrations

import "time"

type ExpenseUploadLog struct {
	ID               uint      `gorm:"primaryKey"`
	UserID           int       `gorm:"not null;index:idx_eul_user_created,priority:1"`
	OriginalFilename string    `gorm:"size:255;not null"`
	OriginalSize     int64     `gorm:"not null;default:0"`
	CompressedSize   int64     `gorm:"not null;default:0"`
	MIMEType         string    `gorm:"size:64;not null;default:''"`
	Status           string    `gorm:"size:24;not null;index"`
	ErrorMessage     *string   `gorm:"type:text"`
	CreatedAt        time.Time `gorm:"index:idx_eul_user_created,priority:2"`
	UpdatedAt        time.Time
}

func (ExpenseUploadLog) TableName() string {
	return "expense_upload_logs"
}

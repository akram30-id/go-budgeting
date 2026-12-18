package migrations

import (
	"time"

	"gorm.io/gorm"
)

type ExpenseAccountHistory struct {
	ID                 uint      `gorm:"primaryKey"`
	UserId             int       `gorm:"not null;index:idx_eah_user_transfer_date,priority:1"`
	OriginAccount      uint      `gorm:"not null;index:idx_eah_origin_transfer_date,priority:1"`
	DestinationAccount uint      `gorm:"not null;index:idx_eah_destination_transfer_date,priority:1"`
	Amount             int64     `gorm:"not null"`
	TransferDate       time.Time `gorm:"type:date;not null;index:idx_eah_user_transfer_date,priority:2;index:idx_eah_origin_transfer_date,priority:2;index:idx_eah_destination_transfer_date,priority:2"`
	Notes              *string   `gorm:"type:text"`
	CreatedAt          time.Time
	UpdatedAt          time.Time
	Origin             ExpenseAccount `gorm:"foreignKey:OriginAccount;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	Destination        ExpenseAccount `gorm:"foreignKey:DestinationAccount;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
}

func (ExpenseAccountHistory) TableName() string {
	return "expense_account_histories"
}

func MigrateExpenseAccountHistories(db *gorm.DB) error {
	return db.AutoMigrate(&ExpenseAccountHistory{})
}

func RollbackExpenseAccountHistories(db *gorm.DB) error {
	return db.Migrator().DropTable(&ExpenseAccountHistory{})
}

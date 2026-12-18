package migrations

import "time"

type ExpenseUserSubscription struct {
	ID         uint `gorm:"primaryKey"`
	UserID     int  `gorm:"not null;uniqueIndex:uidx_eus_user"`
	UsageLimit int  `gorm:"not null;default:0"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func (ExpenseUserSubscription) TableName() string {
	return "expense_user_subscriptions"
}

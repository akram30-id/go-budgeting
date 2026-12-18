package migrations

import "time"

type ExpenseAccount struct {
	ID                 uint      `gorm:"primaryKey" json:"id"`
	ExpenseAccountCode string    `gorm:"index;default:null;size:50;" json:"expense_acc_code"`
	AccountName        string    `gorm:"default:null;size:100" json:"acc_name"`
	Balance            int64     `gorm:"index;default:null;" json:"balances"`
	AccountType        string    `gorm:"index;default:null;size:32;comment:'[Bank, E-Wallet, Tunai, Kredit, Lainnya]'" json:"account_type"`
	Icon               string    `gorm:"default:null;size:16" json:"icon"`
	State              int       `gorm:"index;default:1;size:1;comment='#0 = inactive || #1 = active'" json:"state"`
	UserId             int       `gorm:"index;default:null;comment:'user id of owner'" json:"user_id"`
	CreatedAt          time.Time `gorm:"index;default:null" json:"created_at"`
	UpdatedAt          time.Time `gorm:"default:null" json:"updated_at"`
}

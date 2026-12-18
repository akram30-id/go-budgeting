package migrations

import "time"

type ExpenseBudget struct {
	ID                uint      `gorm:"primaryKey" json:"id"`
	ExpenseBudgetCode string    `gorm:"index;default:null;size:50;" json:"expense_budg_code"`
	ExpenseCategoryId uint      `gorm:"default:null;size:100" json:"category_id"`
	Amount            uint64    `gorm:"default:null;" json:"amount"`
	Month             string    `gorm:"index;default:null;size:50;" json:"month"`
	Period            string    `gorm:"index;default:null;size:16;" json:"period"`
	State             int       `gorm:"index;default:1;size:1;comment='#0 = inactive || #1 = active'" json:"state"`
	UserId            int       `gorm:"index;default:null;comment:'user id of owner'" json:"user_id"`
	CreatedAt         time.Time `gorm:"index;default:null" json:"created_at"`
	UpdatedAt         time.Time `gorm:"default:null" json:"updated_at"`
}

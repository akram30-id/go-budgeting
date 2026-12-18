package migrations

import "time"

type Expense struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	ExpenseCode   string    `gorm:"index;default:null;size:200" json:"expense_code"`
	Amount        uint64    `gorm:"default:null;" json:"amount"`
	Description   string    `gorm:"index;default:null;size:100" json:"description"`
	CategoryId    uint      `gorm:"index;default:null" json:"category_id"`
	Subcategory   string    `gorm:"default:null;size:16" json:"subcategory"`
	State         int       `gorm:"index;default:1;size:1;comment='#0 = inactive || #1 = active'" json:"state"`
	ExpenseDate   time.Time `gorm:"index;default:null" json:"expense_date"`
	AccountId     uint      `gorm:"index;default:null" json:"account_id"`
	PaymentMethod string    `gorm:"index;default:null;size:24" json:"payment_method"`
	Notes         string    `gorm:"default:null;size:200" json:"notes"`
	UserId        uint      `gorm:"index;default:null" json:"user_id"`
	CreatedAt     time.Time `gorm:"index;default:null" json:"created_at"`
	UpdatedAt     time.Time `gorm:"default:null" json:"updated_at"`
}

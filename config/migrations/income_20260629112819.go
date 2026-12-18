package migrations

import "time"

type Income struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	IncomeCode  string    `gorm:"index;default:null;size:50" json:"income_code"`
	TreasuryNo  string    `gorm:"index;default:null;size:50" json:"treasury_no"`
	UserId      uint      `gorm:"index;null" json:"user_id"`
	CategoryId  int       `gorm:"index;default:null" json:"category_id"`
	Amount      uint      `gorm:"default:null" json:"amount"`
	Currency    string    `gorm:"default:null;size:8" json:"currency"`
	Description string    `gorm:"default:null;size:250" json:"description"`
	Status      string    `gorm:"default:null;size:32;comment:'#PAID || #UNPAID || #PENDING'" json:"status"`
	IsActive    int       `gorm:"index;default:1;size:1;comment='#0 = inactive || #1 = active'" json:"is_active"`
	ReceivedAt  time.Time `gorm:"index;default:null" json:"received_at"`
	CreatedAt   time.Time `gorm:"index;default:null" json:"created_at"`
	UpdatedAt   time.Time `gorm:"default:null" json:"updated_at"`
}

type IncomeCategory struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	UserId        uint      `gorm:"index;default:null;comment:'user id of owner'" json:"user_id"`
	CategoryName  string    `gorm:"default:null;size:100" json:"category_name"`
	CategoryColor string    `gorm:"default:null;size:16" json:"category_color"`
	IsActive      int       `gorm:"index;default:1;size:1;comment='#0 = inactive || #1 = active'" json:"is_active"`
	CreatedAt     time.Time `gorm:"index;default:null" json:"created_at"`
	UpdatedAt     time.Time `gorm:"default:null" json:"updated_at"`
}

type IncomeAttachment struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	IncomeCode string    `gorm:"index;default:null;size:50" json:"income_code"`
	FileName   string    `gorm:"default:null;size:250" json:"file_name"`
	Path       string    `gorm:"default:null;size:250" json:"path"`
	CreatedAt  time.Time `gorm:"index;default:null" json:"created_at"`
	UpdatedAt  time.Time `gorm:"default:null" json:"updated_at"`
}

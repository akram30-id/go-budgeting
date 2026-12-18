package migrations

import (
	"time"

	"gorm.io/datatypes"
)

type ExpenseCategory struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	CategoryCode  string         `gorm:"index;default:null;size:200;comment:'slug of its name'" json:"expense_cat_code"`
	CatName       string         `gorm:"default:null;size:100" json:"cat_name"`
	Icon          string         `gorm:"default:null;size:16" json:"icon"`
	Color         string         `gorm:"default:null;size:16" json:"color"`
	State         int            `gorm:"index;default:1;size:1;comment='#0 = inactive || #1 = active'" json:"state"`
	UserId        int            `gorm:"index;default:null;comment:'user id of owner'" json:"user_id"`
	SubCategories datatypes.JSON `gorm:"default:null;type:jsonb" json:"sub_categories"`
	CreatedAt     time.Time      `gorm:"index;default:null" json:"created_at"`
	UpdatedAt     time.Time      `gorm:"default:null" json:"updated_at"`
}

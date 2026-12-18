package migrations

import "time"

type ScanLog struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	DecodedOcr string    `gorm:"default:null;type:text" json:"decoded_ocr"`
	OcrStatus  string    `gorm:"index;default:null;size:50" json:"ocr_status"`
	Llm        string    `gorm:"default:null;size:50" json:"llm"`
	LlmStatus  string    `gorm:"index;default:null;size:50" json:"llm_status"`
	LLMResult  string    `gorm:"default:null;type:text" json:"llm_result"`
	UserId     uint      `gorm:"index;default:null" json:"user_id"`
	CreatedAt  time.Time `gorm:"index;default:null" json:"created_at"`
	UpdatedAt  time.Time `gorm:"default:null" json:"updated_at"`
}

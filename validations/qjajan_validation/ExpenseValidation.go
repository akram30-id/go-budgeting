package qjajanvalidation

import "time"

type CreateExpenseValidation struct {
	Amount        uint64    `json:"amount" validate:"required"`
	Description   string    `json:"description" validate:"required,max=200"`
	CategoryId    uint      `json:"category_id" validate:"required"`
	Subcategory   string    `json:"subcategory" validate:"required,max=50"`
	ExpenseDate   time.Time `json:"date" validate:"required"`
	AccountId     uint      `json:"account_id" validate:"required"`
	PaymentMethod string    `json:"payment_method" validate:"required,max=24"`
	Notes         string    `json:"notes"`
}

type UpdateExpenseValidation struct {
	Amount        uint64    `json:"amount" validate:"required"`
	Description   string    `json:"description" validate:"max=200"`
	CategoryId    uint      `json:"category_id" validate:"required"`
	Subcategory   string    `json:"subcategory" validate:"required,max=50"`
	ExpenseDate   time.Time `json:"date" validate:"required"`
	AccountId     uint      `json:"account_id" validate:"required"`
	PaymentMethod string    `json:"payment_method" validate:"required,max=24"`
	Notes         string    `json:"notes"`
}

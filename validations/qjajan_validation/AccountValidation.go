package qjajanvalidation

type CreateAccountValidation struct {
	AccountName string `json:"account_name" validate:"required,max=50"`
	AccountType string `json:"account_type" validate:"required"`
	Balance     uint   `json:"balance" validate:"required"`
	Icon        string `json:"icon" validate:"required"`
}

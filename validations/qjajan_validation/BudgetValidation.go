package qjajanvalidation

type CreateBudgetValidation struct {
	CategoryId uint   `json:"category_id" validate:"required"`
	Amount     uint64 `json:"amount" validate:"required"`
	Month      string `json:"month" validate:"required,max=50"`
	Periode    string `json:"periode"`
}

type UpdateBudgetValidation struct {
	Amount uint64 `json:"amount" validate:"required"`
}

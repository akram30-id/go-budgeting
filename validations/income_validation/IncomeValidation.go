package incomevalidation

type DetailIncomeValidation struct {
	IncomeCode string `query:"income_code" validate:"required,max=50"`
}

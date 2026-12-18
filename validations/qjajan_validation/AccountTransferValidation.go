package qjajanvalidation

type AccountTransferValidation struct {
	OriginAccount      uint    `json:"origin_account" validate:"required,gt=0"`
	DestinationAccount uint    `json:"destination_account" validate:"required,gt=0"`
	Amount             int64   `json:"amount" validate:"required,gt=0"`
	TransferDate       string  `json:"transfer_date" validate:"required"`
	Notes              *string `json:"notes" validate:"omitempty,max=200"`
}

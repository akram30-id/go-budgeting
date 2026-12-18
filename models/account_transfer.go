package models

type AccountTransferResponse struct {
	OriginAccount      uint    `json:"origin_account"`
	DestinationAccount uint    `json:"destination_account"`
	Amount             int64   `json:"amount"`
	TransferDate       string  `json:"transfer_date"`
	Notes              *string `json:"notes"`
}

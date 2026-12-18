package models

type QjCreateAccountReq struct {
	AccountName string `json:"account_name"`
	AccountType string `json:"account_type"`
	Balance     uint   `json:"balance"`
	Icon        string `json:"icon"`
}

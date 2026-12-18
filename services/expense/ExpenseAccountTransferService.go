package expense

import (
	"errors"
	"math"
	"sort"
	"time"

	"api-budgeting.smartcodex.cloud/config"
	"api-budgeting.smartcodex.cloud/config/migrations"
	"api-budgeting.smartcodex.cloud/helpers"
	"api-budgeting.smartcodex.cloud/models"
	qjajanvalidation "api-budgeting.smartcodex.cloud/validations/qjajan_validation"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	errTransferAccountNotFound = errors.New("transfer account not found")
	errTransferBalanceOverflow = errors.New("transfer exceeds supported balance range")
)

func CreateAccountTransferService(c *fiber.Ctx, req qjajanvalidation.AccountTransferValidation, transferDate time.Time) helpers.ReturnService {
	userId, ok := c.Locals("userId").(int)
	if !ok {
		return helpers.ReturnService{
			Message:  "Gagal mendapatkan informasi user.",
			Code:     "500E01",
			Success:  false,
			HttpCode: 500,
		}
	}

	if req.OriginAccount == req.DestinationAccount {
		return helpers.ReturnService{
			Message:  "Origin and destination accounts must be different.",
			Code:     "400E01",
			Success:  false,
			HttpCode: 400,
		}
	}

	var history migrations.ExpenseAccountHistory
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		accountIDs := []uint{req.OriginAccount, req.DestinationAccount}
		sort.Slice(accountIDs, func(i, j int) bool {
			return accountIDs[i] < accountIDs[j]
		})

		var accounts []migrations.ExpenseAccount
		if err := tx.Table("expense_accounts").
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id IN ? AND user_id = ? AND state = ?", accountIDs, userId, 1).
			Order("id ASC").
			Find(&accounts).Error; err != nil {
			return err
		}
		if len(accounts) != 2 {
			return errTransferAccountNotFound
		}

		accountByID := make(map[uint]migrations.ExpenseAccount, len(accounts))
		for _, account := range accounts {
			accountByID[account.ID] = account
		}
		origin := accountByID[req.OriginAccount]
		destination := accountByID[req.DestinationAccount]
		if origin.ID == 0 || destination.ID == 0 {
			return errTransferAccountNotFound
		}
		if origin.Balance < math.MinInt64+req.Amount || destination.Balance > math.MaxInt64-req.Amount {
			return errTransferBalanceOverflow
		}

		now := time.Now()
		if result := tx.Table("expense_accounts").
			Where("id = ? AND user_id = ? AND state = ?", req.OriginAccount, userId, 1).
			Updates(map[string]interface{}{
				"balance":    gorm.Expr("balance - ?", req.Amount),
				"updated_at": now,
			}); result.Error != nil {
			return result.Error
		} else if result.RowsAffected != 1 {
			return errTransferAccountNotFound
		}

		if result := tx.Table("expense_accounts").
			Where("id = ? AND user_id = ? AND state = ?", req.DestinationAccount, userId, 1).
			Updates(map[string]interface{}{
				"balance":    gorm.Expr("balance + ?", req.Amount),
				"updated_at": now,
			}); result.Error != nil {
			return result.Error
		} else if result.RowsAffected != 1 {
			return errTransferAccountNotFound
		}

		history = migrations.ExpenseAccountHistory{
			UserId:             userId,
			OriginAccount:      req.OriginAccount,
			DestinationAccount: req.DestinationAccount,
			Amount:             req.Amount,
			TransferDate:       transferDate,
			Notes:              req.Notes,
			CreatedAt:          now,
			UpdatedAt:          now,
		}
		return tx.Create(&history).Error
	})
	if err != nil {
		switch {
		case errors.Is(err, errTransferAccountNotFound):
			return helpers.ReturnService{
				Message:  "Account not found.",
				Code:     "404E01",
				Success:  false,
				HttpCode: 404,
			}
		case errors.Is(err, errTransferBalanceOverflow):
			return helpers.ReturnService{
				Message:  "Transfer exceeds supported balance range.",
				Code:     "400E02",
				Success:  false,
				HttpCode: 400,
			}
		default:
			return helpers.ReturnService{
				Message:  "Failed to process account transfer.",
				Code:     "500E02",
				Success:  false,
				HttpCode: 500,
			}
		}
	}

	return helpers.ReturnService{
		Message: "success",
		Code:    "200S01",
		Success: true,
		Data: models.AccountTransferResponse{
			OriginAccount:      history.OriginAccount,
			DestinationAccount: history.DestinationAccount,
			Amount:             history.Amount,
			TransferDate:       transferDate.Format("2006-01-02"),
			Notes:              history.Notes,
		},
		HttpCode: 200,
	}
}

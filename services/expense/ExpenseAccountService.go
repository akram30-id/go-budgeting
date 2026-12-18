package expense

import (
	"strconv"
	"time"

	"api-budgeting.smartcodex.cloud/config"
	"api-budgeting.smartcodex.cloud/config/migrations"
	"api-budgeting.smartcodex.cloud/helpers"
	"api-budgeting.smartcodex.cloud/models"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func CreateAccountService(c *fiber.Ctx, req *models.QjCreateAccountReq) helpers.ReturnService {

	db := config.DB

	userId, ok := c.Locals("userId").(int)
	if !ok {
		return helpers.ReturnService{
			Message:  "Gagal mendapatkan informasi user.",
			Code:     "500E01",
			Success:  false,
			HttpCode: 500,
		}
	}

	if uint64(req.Balance) > uint64(1<<63-1) {
		return helpers.ReturnService{
			Message:  "Terjadi kesalahan saat menyimpan akun baru. (500E02)",
			Code:     "500E02",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	account := migrations.ExpenseAccount{
		AccountName: req.AccountName,
		Balance:     int64(req.Balance),
		AccountType: req.AccountType,
		Icon:        req.Icon,
		State:       1,
		UserId:      userId,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := db.Table("expense_accounts").Create(&account).Error; err != nil {
		return helpers.ReturnService{
			Message:  "Terjadi kesalahan saat menyimpan akun baru. (500E02)",
			Code:     "500E02",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	accountIdStr := strconv.Itoa(int(account.ID))

	accountCode := helpers.StrPadRight("ACC", 10, "0") + accountIdStr

	if err := db.Table("expense_accounts").Where("id = ?", account.ID).Update("expense_account_code", accountCode).Error; err != nil {
		return helpers.ReturnService{
			Message:  "Terjadi kesalahan saat menyimpan akun baru. (500E03)",
			Code:     "500E03",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	account.ExpenseAccountCode = accountCode

	return helpers.ReturnService{
		Message:  "Akun berhasil dibuat. (200S01)",
		Code:     "200S01",
		Success:  true,
		Data:     account,
		HttpCode: 200,
	}

}

func GetListAccountService(c *fiber.Ctx) helpers.ReturnService {

	db := config.DB

	userId, ok := c.Locals("userId").(int)
	if !ok {
		return helpers.ReturnService{
			Message:  "Gagal mendapatkan informasi user.",
			Code:     "500E01",
			Success:  false,
			HttpCode: 500,
		}
	}

	type ListAccount struct {
		ID                 uint   `json:"id"`
		ExpenseAccountCode string `json:"account_code"`
		AccountName        string `json:"account_name"`
		Balance            int64  `json:"balance"`
		AccountType        string `json:"account_type"`
		Icon               string `json:"string"`
	}

	var listAccount []ListAccount

	if err := db.Table("expense_accounts").Select("id, expense_account_code, account_name, balance, account_type, icon").Where("user_id = ?", userId).Where("state = ?", 1).Scan(&listAccount).Error; err != nil {
		return helpers.ReturnService{
			Message:  "Terjadi kesalahan saat mengambil list akun. (500E01)",
			Code:     "500E01",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	return helpers.ReturnService{
		Message:  "Sukses.",
		Code:     "200S01",
		Success:  true,
		Data:     listAccount,
		HttpCode: 200,
	}

}

func UpdateAccountService(c *fiber.Ctx, req *models.QjCreateAccountReq, accountId uint) helpers.ReturnService {
	db := config.DB

	userId, ok := c.Locals("userId").(int)
	if !ok {
		return helpers.ReturnService{
			Message:  "Gagal mendapatkan informasi user.",
			Code:     "500E01",
			Success:  false,
			HttpCode: 500,
		}
	}

	var id uint

	if err := db.Table("expense_accounts").Select("id").Where("id = ?", accountId).Where("state = ?", 1).Where("user_id = ?", userId).Limit(1).Scan(&id).Error; err != nil {
		return helpers.ReturnService{
			Message:  "Terjadi kesalahan saat pengecekan akun. (500E01)",
			Code:     "500E01",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	if id < 1 {
		return helpers.ReturnService{
			Message:  "Data tidak ditemukan. (404E01)",
			Code:     "404E01",
			Success:  false,
			Data:     nil,
			HttpCode: 404,
		}
	}

	var account migrations.ExpenseAccount
	err := db.Transaction(func(tx *gorm.DB) error {

		if err := tx.Table("expense_accounts").
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", accountId).
			Updates(map[string]interface{}{
				"account_name": req.AccountName,
				"balance":      req.Balance,
				"account_type": req.AccountType,
				"icon":         req.Icon,
				"updated_at":   time.Now(),
			}).
			Error; err != nil {
			return err
		}

		if err := tx.Model(&account).Where("id = ?", accountId).First(&account).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return helpers.ReturnService{
			Message:  "Terjadi kesalahan saat update akun. (500E02)",
			Code:     "500E03",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	return helpers.ReturnService{
		Message:  "Sukses. (200S01)",
		Code:     "200S01",
		Success:  true,
		Data:     account,
		HttpCode: 200,
	}
}

func DeleteAccountService(c *fiber.Ctx, accountId uint) helpers.ReturnService {
	db := config.DB

	userId, ok := c.Locals("userId").(int)
	if !ok {
		return helpers.ReturnService{
			Message:  "Gagal mendapatkan informasi user.",
			Code:     "500E01",
			Success:  false,
			HttpCode: 500,
		}
	}

	var id uint

	if err := db.Table("expense_accounts").Select("id").Where("id = ?", accountId).Where("state = ?", 1).Where("user_id = ?", userId).Limit(1).Scan(&id).Error; err != nil {
		return helpers.ReturnService{
			Message:  "Terjadi kesalahan saat pengecekan akun. (500E01)",
			Code:     "500E01",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	if id < 1 {
		return helpers.ReturnService{
			Message:  "Data tidak ditemukan. (404E01)",
			Code:     "404E01",
			Success:  false,
			Data:     nil,
			HttpCode: 404,
		}
	}

	if err := db.Table("expense_accounts").
		Where("id = ?", accountId).
		Updates(map[string]interface{}{
			"state":      0,
			"updated_at": time.Now(),
		}).
		Error; err != nil {
		return helpers.ReturnService{
			Message:  "Terjadi kesalahan saat update akun. (500E02)",
			Code:     "500E03",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	return helpers.ReturnService{
		Message:  "Sukses. (200S01)",
		Code:     "200S01",
		Success:  true,
		Data:     nil,
		HttpCode: 200,
	}
}

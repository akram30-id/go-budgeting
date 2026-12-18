package expense

import (
	"errors"
	"sort"
	"time"

	"api-budgeting.smartcodex.cloud/config"
	"api-budgeting.smartcodex.cloud/config/migrations"
	"api-budgeting.smartcodex.cloud/helpers"
	qjajanvalidation "api-budgeting.smartcodex.cloud/validations/qjajan_validation"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func CreateExpenseService(c *fiber.Ctx, req qjajanvalidation.CreateExpenseValidation) helpers.ReturnService {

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

	expenseCode := helpers.Slugify(req.Description)

	var existingExpenseId uint

	if err := db.Table("expenses AS a").
		Select("a.id AS existing_expense_id").
		Where("a.user_id = ?", userId).
		Where("a.state = ?", 1).
		Where("a.category_id = ?", req.CategoryId).
		Where("a.expense_code = ?", expenseCode).
		Scan(&existingExpenseId).Error; err != nil {
		return helpers.ReturnService{
			Message:  "Terjadi kesalahan saat pengecekan data, silahkan coba lagi nanti. (500E02)",
			Code:     "500E02",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	if existingExpenseId > 0 {
		return helpers.ReturnService{
			Message:  "Pengeluaran di kategori ini udah ada. Coba pake deskripsi lain. (500E03)",
			Code:     "500E03",
			Success:  false,
			Data:     existingExpenseId,
			HttpCode: 500,
		}
	}

	expense := migrations.Expense{
		Amount:        req.Amount,
		ExpenseCode:   expenseCode,
		Description:   req.Description,
		CategoryId:    req.CategoryId,
		Subcategory:   req.Subcategory,
		ExpenseDate:   req.ExpenseDate,
		State:         1,
		AccountId:     req.AccountId,
		PaymentMethod: req.PaymentMethod,
		Notes:         req.Notes,
		UserId:        uint(userId),
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	err := db.Transaction(func(tx *gorm.DB) error {

		if err := tx.Table("expenses").Create(&expense).Error; err != nil {
			return err
		}

		result := tx.Table("expense_accounts").
			Where("id = ?", req.AccountId).
			Where("user_id = ?", userId).
			Where("state = ?", 1).
			Updates(map[string]interface{}{
				"balance":    gorm.Expr("balance - ?", expense.Amount),
				"updated_at": time.Now(),
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}

		return nil
	})

	if err != nil {
		return helpers.ReturnService{
			Message:  "Terjadi kesalahan saat menyimpan pengeluaran baru. (500E04)",
			Code:     "500E04",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	return helpers.ReturnService{
		Message:  "Berhasil menyimpan.",
		Code:     "200S01",
		Success:  true,
		Data:     expense,
		HttpCode: 200,
	}

}

func GetListExpenseService(c *fiber.Ctx, month string, page int, keywords string, category uint, account uint, paymentMethod string) helpers.ReturnService {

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

	if page <= 1 {
		page = 1
	}

	limit := 20

	offset := (page - 1) * limit

	type Expenses struct {
		ID            uint   `json:"id"`
		Description   string `json:"description"`
		ExpenseDate   string `json:"expense_date"`
		CatName       string `json:"category_name"`
		Icon          string `json:"icon"`
		PaymentMethod string `json:"payment_method"`
		Amount        uint64 `json:"amount"`
		AccountName   string `json:"account_name"`
	}

	var expenses []Expenses

	getExepenses := db.Debug().Table("expenses AS a").
		Select("a.id, a.description, a.expense_date, b.cat_name, b.icon, a.payment_method, a.amount, c.account_name").
		Joins("JOIN expense_categories AS b ON a.category_id=b.id").
		Joins("JOIN expense_accounts AS c ON a.account_id=c.id").
		Where("a.user_id = ?", userId).
		Where("a.state = ?", 1).
		Where("expense_date >= (? || '-01')::date", month).
		Where("expense_date < ((? || '-01')::date + INTERVAL '1 month')", month)

	if keywords != "" {
		getExepenses = getExepenses.Where("a.description ILIKE ?", "%"+keywords+"%")
	}

	if category != 0 {
		getExepenses = getExepenses.Where("a.category_id = ?", category)
	}

	if account != 0 {
		getExepenses = getExepenses.Where("account_id = ?", account)
	}

	if paymentMethod != "" {
		getExepenses = getExepenses.Where("payment_method = ?", paymentMethod)
	}

	getExepenses = getExepenses.
		Order("a.updated_at DESC, a.id DESC").
		Offset(offset).
		Limit(limit).
		Scan(&expenses)

	if getExepenses.Error != nil {
		return helpers.ReturnService{
			Message:  "Terjadi kesalahan saat mendapatkan data pengeluaran. (500E02)",
			Code:     "500E02",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	return helpers.ReturnService{
		Message:  "Sukses.",
		Code:     "200S01",
		Success:  true,
		Data:     expenses,
		HttpCode: 200,
	}
}

func GetDetailExpenseService(c *fiber.Ctx, expenseId uint) helpers.ReturnService {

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

	type Expense struct {
		ID            uint   `json:"id"`
		Description   string `json:"description"`
		ExpenseDate   string `json:"expense_date"`
		CatName       string `json:"category_name"`
		Icon          string `json:"icon"`
		PaymentMethod string `json:"payment_method"`
		Amount        uint64 `json:"amount"`
		AccountName   string `json:"account_name"`
	}

	var expense Expense

	getExepenses := db.Debug().Table("expenses AS a").
		Select("a.id, a.description, a.expense_date, b.cat_name, b.icon, a.payment_method, a.amount, c.account_name").
		Joins("JOIN expense_categories AS b ON a.category_id=b.id").
		Joins("JOIN expense_accounts AS c ON a.account_id=c.id").
		Where("a.user_id = ?", userId).
		Where("a.state = ?", 1).
		Where("a.id = ?", expenseId).
		Limit(1).
		Scan(&expense)

	if getExepenses.Error != nil {
		return helpers.ReturnService{
			Message:  "Terjadi kesalahan saat mendapatkan data pengeluaran. (500E02)",
			Code:     "500E02",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	if expense.ID < 1 {
		return helpers.ReturnService{
			Message:  "Pengeluaran tidak ditemukan. (404E01)",
			Code:     "404E01",
			Success:  false,
			Data:     nil,
			HttpCode: 404,
		}
	}

	return helpers.ReturnService{
		Message:  "Sukses.",
		Code:     "200S01",
		Success:  true,
		Data:     expense,
		HttpCode: 200,
	}

}

func UpdateExpenseService(c *fiber.Ctx, expenseId uint, req qjajanvalidation.UpdateExpenseValidation) helpers.ReturnService {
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

	expense := migrations.Expense{
		Amount:        req.Amount,
		CategoryId:    req.CategoryId,
		Subcategory:   req.Subcategory,
		ExpenseDate:   req.ExpenseDate,
		AccountId:     req.AccountId,
		PaymentMethod: req.PaymentMethod,
		Notes:         req.Notes,
		State:         1,
		UserId:        uint(userId),
		UpdatedAt:     time.Now(),
	}

	var originalExpense migrations.Expense
	expenseNotFound := false
	expenseReadFailed := false
	descriptionNotAllowed := false
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Table("expenses").
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("user_id = ?", userId).
			Where("state = ?", 1).
			Where("id = ?", expenseId).
			First(&originalExpense).Error; err != nil {
			expenseNotFound = errors.Is(err, gorm.ErrRecordNotFound)
			expenseReadFailed = !expenseNotFound
			return err
		}

		if req.Description != "" {
			descriptionNotAllowed = true
			return errors.New("expense description cannot be updated")
		}

		if originalExpense.AccountId != req.AccountId || originalExpense.Amount != req.Amount {
			accountIDs := []uint{originalExpense.AccountId}
			if req.AccountId != originalExpense.AccountId {
				accountIDs = append(accountIDs, req.AccountId)
			}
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
			if len(accounts) != len(accountIDs) {
				return gorm.ErrRecordNotFound
			}

			now := time.Now()
			if originalExpense.AccountId == req.AccountId {
				result := tx.Table("expense_accounts").
					Where("id = ? AND user_id = ? AND state = ?", originalExpense.AccountId, userId, 1).
					Updates(map[string]interface{}{
						"balance":    gorm.Expr("balance + ? - ?", originalExpense.Amount, req.Amount),
						"updated_at": now,
					})
				if result.Error != nil {
					return result.Error
				}
				if result.RowsAffected != 1 {
					return gorm.ErrRecordNotFound
				}
			} else {
				originalResult := tx.Table("expense_accounts").
					Where("id = ? AND user_id = ? AND state = ?", originalExpense.AccountId, userId, 1).
					Updates(map[string]interface{}{
						"balance":    gorm.Expr("balance + ?", originalExpense.Amount),
						"updated_at": now,
					})
				if originalResult.Error != nil {
					return originalResult.Error
				}
				if originalResult.RowsAffected != 1 {
					return gorm.ErrRecordNotFound
				}

				newResult := tx.Table("expense_accounts").
					Where("id = ? AND user_id = ? AND state = ?", req.AccountId, userId, 1).
					Updates(map[string]interface{}{
						"balance":    gorm.Expr("balance - ?", req.Amount),
						"updated_at": now,
					})
				if newResult.Error != nil {
					return newResult.Error
				}
				if newResult.RowsAffected != 1 {
					return gorm.ErrRecordNotFound
				}
			}
		}

		result := tx.Table("expenses").
			Where("id = ? AND user_id = ? AND state = ?", expenseId, userId, 1).
			Updates(&expense)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
	if expenseNotFound {
		return helpers.ReturnService{
			Message:  "Pengeluaran tidak ditemukan. (404E01)",
			Code:     "404E01",
			Success:  false,
			Data:     nil,
			HttpCode: 404,
		}
	}
	if descriptionNotAllowed {
		return helpers.ReturnService{
			Message:  "Action ini tidak dapat diproses. (400E02)",
			Code:     "400E02",
			Success:  false,
			Data:     nil,
			HttpCode: 400,
		}
	}
	if err != nil && expenseReadFailed {
		return helpers.ReturnService{
			Message:  "Terjadi kesalahan saat pengecekan data, silahkan coba lagi nanti. (500E02)",
			Code:     "500E02",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}
	if err != nil {
		return helpers.ReturnService{
			Message:  "Terjadi kesalahan saat menyimpan pengeluaran, silahkan coba lagi nanti. (500E04)",
			Code:     "500E04",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	return helpers.ReturnService{
		Message:  "Sukses.",
		Code:     "200S01",
		Success:  true,
		Data:     expense,
		HttpCode: 200,
	}

}

func DeleteExpenseService(c *fiber.Ctx, expenseId uint) helpers.ReturnService {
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

	expenseNotFound := false
	err := db.Transaction(func(tx *gorm.DB) error {
		var expense migrations.Expense
		if err := tx.Table("expenses").
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("user_id = ?", userId).
			Where("state = ?", 1).
			Where("id = ?", expenseId).
			First(&expense).Error; err != nil {
			expenseNotFound = errors.Is(err, gorm.ErrRecordNotFound)
			return err
		}

		var account migrations.ExpenseAccount
		if err := tx.Table("expense_accounts").
			Select("id").
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", expense.AccountId).
			Where("user_id = ?", userId).
			First(&account).Error; err != nil {
			return err
		}

		accountUpdate := tx.Table("expense_accounts").
			Where("id = ?", expense.AccountId).
			Where("user_id = ?", userId).
			Update("balance", gorm.Expr("balance + ?", expense.Amount))
		if accountUpdate.Error != nil {
			return accountUpdate.Error
		}

		expenseUpdate := tx.Table("expenses").
			Where("id = ?", expenseId).
			Where("user_id = ?", userId).
			Where("state = ?", 1).
			Updates(map[string]interface{}{
				"state":      0,
				"updated_at": time.Now(),
			})
		if expenseUpdate.Error != nil {
			return expenseUpdate.Error
		}
		if expenseUpdate.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}

		return nil
	})
	if expenseNotFound {
		return helpers.ReturnService{
			Message:  "Pengeluaran tidak ditemukan. (404E01)",
			Code:     "404E01",
			Success:  false,
			Data:     nil,
			HttpCode: 404,
		}
	}
	if err != nil {
		return helpers.ReturnService{
			Message:  "Terjadi kesalahan saat menyimpan pengeluaran, silahkan coba lagi nanti. (500E04)",
			Code:     "500E04",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	return helpers.ReturnService{
		Message:  "Sukses.",
		Code:     "200S01",
		Success:  true,
		Data:     nil,
		HttpCode: 200,
	}

}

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
)

func CreateBudgetService(c *fiber.Ctx, req models.CreateBudgetReq) helpers.ReturnService {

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

	var categoryId uint

	if err := db.Table("expense_categories").
		Select("id AS category_id").
		Where("id = ?", req.CategoryId).
		Where("state = ?", 1).
		Where("user_id = ?", userId).
		Scan(&categoryId).Error; err != nil {
		return helpers.ReturnService{
			Message:  "Terjadi kesalahan saat pengecekan kategori. (500E02)",
			Code:     "500E02",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	if categoryId < 1 {
		return helpers.ReturnService{
			Message:  "Kategori tidak ditemukan, silahkan bikin dulu. (404E01)",
			Code:     "404E01",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	var id uint

	if err := db.Table("expense_budgets").
		Select("id").
		Where("expense_category_id = ?", categoryId).
		Where("state = ?", 1).
		Where("month = ?", req.Month).
		Where("user_id = ?", userId).
		Scan(&id).Error; err != nil {
		return helpers.ReturnService{
			Message:  "Terjadi kesalahan saat menyimpan akun baru. (500E03)",
			Code:     "500E03",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	if id > 0 {
		return helpers.ReturnService{
			Message:  "Budget untuk kategori ini sudah ada di bulan tersebut. (400E01)",
			Code:     "400E01",
			Success:  false,
			Data:     nil,
			HttpCode: 400,
		}
	}

	budget := migrations.ExpenseBudget{
		ExpenseCategoryId: req.CategoryId,
		Amount:            req.Amount,
		Period:            "monthly",
		State:             1,
		Month:             req.Month,
		UserId:            userId,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	err := db.Transaction(func(tx *gorm.DB) error {

		if err := tx.Table("expense_budgets").Create(&budget).Error; err != nil {
			return err
		}

		budgetIdStr := strconv.Itoa(int(budget.ID))

		budgetCode := helpers.StrPadRight("BGT", 10, "0") + budgetIdStr

		if err := tx.Table("expense_budgets").
			Where("id = ?", budget.ID).
			Update("expense_budget_code", budgetCode).
			Error; err != nil {
			return err
		}

		budget.ExpenseBudgetCode = budgetCode

		return nil
	})

	if err != nil {
		return helpers.ReturnService{
			Message:  "Terjadi kesalahan saat menyimpan data budget, silahkan coba lagi nanti. (500E04)",
			Code:     "500E04",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	return helpers.ReturnService{
		Message:  "Budget berhasil dibuat. (200S01)",
		Code:     "200S01",
		Success:  true,
		Data:     budget,
		HttpCode: 200,
	}
}

func GetBudgetList(c *fiber.Ctx, month string) helpers.ReturnService {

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

	type ListBudget struct {
		ID                uint   `json:"id"`
		ExpenseBudgetCode string `json:"budget_code"`
		Amount            uint64 `json:"amount"`
		CreatedAt         string `json:"created_at"`
		Month             string `json:"month"`
		Period            string `json:"period"`
		CategoryName      string `json:"category_name"`
		Icon              string `json:"icon"`
		Color             string `json:"color"`
		TotalExpenses     uint   `json:"total_expenses"`
	}

	var budget []ListBudget
	expenseMonthFilter := "DATE_FORMAT(e.expense_date, '%Y-%m') = ?"
	if db.Dialector.Name() == "postgres" {
		expenseMonthFilter = "TO_CHAR(e.expense_date, 'YYYY-MM') = ?"
	}

	if err := db.Debug().Table("expense_budgets AS a").
		Select("a.id, a.expense_budget_code, a.amount, a.created_at, a.month, a.period, b.cat_name AS category_name, b.icon, b.color, (select SUM(e.amount) from expenses e where e.category_id = a.expense_category_id and e.user_id = a.user_id and e.state = 1 and "+expenseMonthFilter+") as total_expenses", month).
		Joins("JOIN expense_categories AS b ON a.expense_category_id=b.id").
		Where("a.user_id = ?", userId).
		Where("a.state = ?", 1).
		Where("a.month = ?", month).
		Scan(&budget).Error; err != nil {
		return helpers.ReturnService{
			Message:  "Terjadi kesalahan saat mengambil budget, silahkan coba lagi nanti. (500E02)",
			Code:     "500E02",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	return helpers.ReturnService{
		Message:  "Sukses. (200S01)",
		Code:     "200S01",
		Success:  true,
		Data:     budget,
		HttpCode: 200,
	}
}

func GetBudgetDetail(c *fiber.Ctx, budgetId uint) helpers.ReturnService {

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

	type ListBudget struct {
		ID                uint   `json:"id"`
		ExpenseBudgetCode string `json:"budget_code"`
		Amount            uint64 `json:"amount"`
		CreatedAt         string `json:"created_at"`
		Month             string `json:"month"`
		Period            string `json:"period"`
		CategoryName      string `json:"category_name"`
		Icon              string `json:"icon"`
		Color             string `json:"color"`
		TotalExpenses     uint   `json:"total_expenses"`
	}

	var budget ListBudget

	if err := db.Debug().Table("expense_budgets AS a").
		Select("a.id, a.expense_budget_code, a.amount, a.created_at, a.month, a.period, b.cat_name AS category_name, b.icon, b.color, (select SUM(e.amount ) from expenses e where e.category_id = a.expense_category_id and e.user_id = 2 and e.state = 1) as total_expenses").
		Joins("JOIN expense_categories AS b ON a.expense_category_id=b.id").
		Where("a.id = ?", budgetId).
		Where("a.user_id = ?", userId).
		Where("a.state = ?", 1).
		Scan(&budget).Error; err != nil {
		return helpers.ReturnService{
			Message:  "Terjadi kesalahan saat mengambil budget, silahkan coba lagi nanti. (500E02)",
			Code:     "500E02",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	if budget.ID == 0 {
		return helpers.ReturnService{
			Message:  "Data budget gak ketemu nih. (404E01)",
			Code:     "404E01",
			Success:  false,
			Data:     nil,
			HttpCode: 404,
		}
	}

	return helpers.ReturnService{
		Message:  "Sukses. (200S01)",
		Code:     "200S01",
		Success:  true,
		Data:     budget,
		HttpCode: 200,
	}
}

func UpdateBudgetService(c *fiber.Ctx, amount uint, budgetId uint) helpers.ReturnService {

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

	var budget migrations.ExpenseBudget

	err := db.Debug().Table("expense_budgets").
		Select("*").
		Where("user_id = ?", userId).
		Where("id = ?", budgetId).
		Where("state = ?", 1).
		Scan(&budget).Error

	if err != nil {
		return helpers.ReturnService{
			Message:  "Terjadi kesalahan pengecekan data budget, silahkan coba lagi nanti. (500E03)",
			Code:     "500E03",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	if budget.ID == 0 {
		return helpers.ReturnService{
			Message:  "Budget tidak ditemukan. (404E01)",
			Code:     "404E01",
			Success:  false,
			Data:     nil,
			HttpCode: 404,
		}
	}

	errUpdate := db.Debug().Table("expense_budgets").
		Where("id = ?", budgetId).
		Where("user_id = ?", userId).
		Updates(map[string]interface{}{
			"amount": amount,
		}).Error

	if errUpdate != nil {
		return helpers.ReturnService{
			Message:  "Terjadi kesalahan saat mengupdate data budget, silahkan coba lagi nanti. (500E04)",
			Code:     "500E04",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	return helpers.ReturnService{
		Message:  "Budget berhasil diupdate.",
		Code:     "200S01",
		Success:  true,
		Data:     nil,
		HttpCode: 200,
	}
}

func DeleteBudgetService(c *fiber.Ctx, budgetId uint) helpers.ReturnService {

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

	if err := db.Debug().Table("expense_budgets AS a").
		Select("a.id").
		Joins("JOIN expense_categories AS b ON a.expense_category_id=b.id").
		Where("a.id = ?", budgetId).
		Where("a.user_id = ?", userId).
		Where("a.state = ?", 1).
		Scan(&id).Error; err != nil {
		return helpers.ReturnService{
			Message:  "Terjadi kesalahan saat mengambil budget, silahkan coba lagi nanti. (500E02)",
			Code:     "500E02",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	if id == 0 {
		return helpers.ReturnService{
			Message:  "Data budget gak ketemu nih. (404E01)",
			Code:     "404E01",
			Success:  false,
			Data:     nil,
			HttpCode: 404,
		}
	}

	if err := db.Table("expense_budgets").
		Where("id = ?", budgetId).
		Updates(map[string]interface{}{
			"state": 0,
		}).Error; err != nil {
		return helpers.ReturnService{
			Message:  "Gagal saat mencoba hapus data budget. (500E03)",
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

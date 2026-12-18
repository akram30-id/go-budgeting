package income

import (
	"api-budgeting.smartcodex.cloud/config"
	"api-budgeting.smartcodex.cloud/helpers"
	"github.com/gofiber/fiber/v2"
)

func ListIncomeService(c *fiber.Ctx) helpers.ReturnService {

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

	type ListIncome struct {
		IncomeCode  string
		Amount      uint
		Currency    string
		Description string
		Status      string
		CategoryId  uint
		ReceivedAt  string
		CreatedAt   string
	}

	var listIncome []ListIncome

	getListIncome := db.Table("incomes AS a").
		Select("a.income_code, a.amount, a.currency, a.description, a.status, a.category_id, a.received_at, a.created_at").
		Where("is_active = ?", 1).
		Where("user_id = ?", userId).
		Order("a.id DESC").Scan(&listIncome)

	if getListIncome.Error != nil {
		return helpers.ReturnService{
			Message:  "Gagal saat mendapatkan list income.",
			Code:     "500E01",
			Success:  false,
			HttpCode: 500,
		}
	}

	if len(listIncome) == 0 {
		return helpers.ReturnService{
			Message:  "List income tidak ditemukan.",
			Code:     "404E01",
			Success:  false,
			HttpCode: 404,
		}
	}

	type Response struct {
		IncomeCode  string            `json:"income_code"`
		Amount      uint              `json:"amount"`
		Currency    string            `json:"currency"`
		Description string            `json:"description"`
		Status      string            `json:"status"`
		Categories  map[string]string `json:"categories"`
		ReceivedAt  string            `json:"received_at"`
		CreatedAt   string            `json:"created_at"`
	}

	var responseList []Response

	for _, val := range listIncome {
		type IncomeCategory struct {
			CategoryName  string
			CategoryColor string
		}

		var incomeCategory IncomeCategory

		getIncomeCategory := db.Table("income_categories AS a").
			Select("a.category_name, a.category_color").
			Where("user_id = ?", userId).
			Where("id = ?", val.CategoryId).
			Where("is_active = ?", 1).
			Limit(1).Scan(&incomeCategory)

		if getIncomeCategory.Error != nil {
			return helpers.ReturnService{
				Message:  "Terjadi kesalahan saat mendapatkan kategori income.",
				Code:     "500E02",
				Success:  false,
				HttpCode: 500,
			}
		}

		if incomeCategory.CategoryName == "" {
			incomeCategory.CategoryName = "Uncategorized"
			incomeCategory.CategoryColor = "#c3c7c5"
		}

		responseList = append(responseList, Response{
			IncomeCode:  val.IncomeCode,
			Amount:      val.Amount,
			Currency:    val.Currency,
			Description: val.Description,
			Status:      val.Status,
			Categories: map[string]string{
				"category_name":  incomeCategory.CategoryName,
				"category_color": incomeCategory.CategoryColor,
			},
			ReceivedAt: val.ReceivedAt,
			CreatedAt:  val.CreatedAt,
		})
	}

	return helpers.ReturnService{
		Message:  "OK",
		Success:  true,
		Code:     "200S01",
		Data:     responseList,
		HttpCode: 200,
	}

}

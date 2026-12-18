package income

import (
	"api-budgeting.smartcodex.cloud/config"
	"api-budgeting.smartcodex.cloud/helpers"
	"api-budgeting.smartcodex.cloud/models"
	"github.com/gofiber/fiber/v2"
)

func DetailIncomeService(income models.ReqIncomeDetail, c *fiber.Ctx) helpers.ReturnService {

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

	type IncomeDetail struct {
		IncomeCode    string
		Amount        uint
		Currency      string
		Description   string
		Status        string
		CategoryId    uint
		ReceivedAt    string
		CreatedAt     string
		FileName      string
		Path          string
		CategoryName  string
		CategoryColor string
	}

	var incomeDetail IncomeDetail

	detailIncome := db.Table("incomes AS a").
		Joins("JOIN income_categories AS c ON a.category_id=c.id").
		Select("a.income_code, a.amount, a.currency, a.description, a.status, a.category_id, a.received_at, a.created_at, c.category_name, c.category_color").
		Where("a.user_id = ?", userId).
		Where("a.income_code = ?", income.IncomeCode).
		Where("a.is_active = 1").Scan(&incomeDetail)

	if detailIncome.Error != nil {
		return helpers.ReturnService{
			Message:  "Gagal saat mendapatkan data income.",
			Code:     "500E01",
			Success:  false,
			HttpCode: 500,
		}
	}

	if incomeDetail.IncomeCode == "" {
		return helpers.ReturnService{
			Message:  "Data income tidak ditemukan.",
			Code:     "404E01",
			Success:  false,
			HttpCode: 404,
		}
	}

	errListPhotos, listPhotos := getIncomeAttachments(incomeDetail.IncomeCode)
	if errListPhotos != nil {
		return helpers.ReturnService{
			Message:  "Gagal saat mendapatkan data income.",
			Code:     "500E02",
			Success:  false,
			HttpCode: 500,
		}
	}

	response := map[string]any{
		"income_code": incomeDetail.IncomeCode,
		"amount":      incomeDetail.Amount,
		"currency":    incomeDetail.Currency,
		"description": incomeDetail.Description,
		"status":      incomeDetail.Status,
		"received_at": incomeDetail.ReceivedAt,
		"created_at":  incomeDetail.CreatedAt,
		"category": map[string]string{
			"category_name":  incomeDetail.CategoryName,
			"category_color": incomeDetail.CategoryColor,
		},
		"attachments": listPhotos,
	}

	return helpers.ReturnService{
		Message:  "OK",
		Success:  true,
		Code:     "200S01",
		Data:     response,
		HttpCode: 200,
	}

}

func getIncomeAttachments(incomeCode string) (error, []string) {

	db := config.DB

	type ListPhotos struct {
		FileName string
		Path     string
	}

	var listPhotos []ListPhotos

	var data []string

	attachments := db.Table("income_attachments").
		Select("file_name, path").
		Where("income_code = ?", incomeCode).
		Limit(10).Scan(&listPhotos)

	if attachments.Error != nil {
		return attachments.Error, data
	}

	if len(listPhotos) < 1 {
		return nil, data
	}

	for _, val := range listPhotos {
		data = append(data, val.Path+val.FileName)
	}

	return nil, data

}

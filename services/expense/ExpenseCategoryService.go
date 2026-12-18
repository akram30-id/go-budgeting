package expense

import (
	"time"

	"strconv"

	"api-budgeting.smartcodex.cloud/config"
	"api-budgeting.smartcodex.cloud/config/migrations"
	"api-budgeting.smartcodex.cloud/helpers"
	"api-budgeting.smartcodex.cloud/models"
	"github.com/gofiber/fiber/v2"
	"gorm.io/datatypes"
)

func ListCategories(c *fiber.Ctx) helpers.ReturnService {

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

	type ExpenseData struct {
		ID            uint           `json:"id"`
		CategoryCode  string         `json:"category_code"`
		Name          string         `json:"name"`
		Icon          string         `json:"icon"`
		Color         string         `json:"color"`
		SubCategories datatypes.JSON `json:"subcategories"`
	}

	var expenseData []ExpenseData

	err := db.Table("expense_categories AS ec").Select("ec.id, ec.category_code, ec.cat_name AS name, ec.icon, ec.color, ec.sub_categories").Where("user_id = ?", userId).Where("state = ?", 1).Scan(&expenseData).Error

	if err != nil {
		return helpers.ReturnService{
			Message: "Terjadi kesalahan pada server. Silahkan coba lagi.",
			// Message:  err.Error(),
			Code:     "500E01",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	if len(expenseData) < 1 {
		return helpers.ReturnService{
			Message:  "Gak ada data ditemukan.",
			Code:     "404E01",
			Success:  false,
			Data:     nil,
			HttpCode: 404,
		}
	}

	return helpers.ReturnService{
		Message:  "OK.",
		Code:     "200S01",
		Success:  true,
		Data:     expenseData,
		HttpCode: 200,
	}

}

func CreateCategoryService(c *fiber.Ctx, req models.CreateCategoryReq) helpers.ReturnService {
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

	slugify := helpers.Slugify(req.CategoryName)

	var id uint
	err := db.Table("expense_categories").
		Select("id").
		Where("category_code = ?", slugify).
		Where("user_id = ?", userId).
		Where("state = ?", 1).
		Limit(1).
		Scan(&id).Error
	if err != nil {
		return helpers.ReturnService{
			Message:  "Terjadi kesalahan pada server. Silahkan coba lagi nanti. (500E01)",
			Code:     "500E01",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	if id > 0 {
		return helpers.ReturnService{
			Message:  "Kategori ini sudah ada. Coba pake nama lain deh. (401E01)",
			Code:     "401E01",
			Success:  false,
			Data:     nil,
			HttpCode: 401,
		}
	}

	category := migrations.ExpenseCategory{
		CategoryCode:  slugify,
		CatName:       req.CategoryName,
		Icon:          req.Icon,
		Color:         req.Color,
		State:         1,
		UserId:        userId,
		SubCategories: req.SubCategories,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := db.Table("expense_categories").Create(&category).Error; err != nil {
		return helpers.ReturnService{
			Message:  "Terjadi kesalahan pada server. Silahkan coba lagi nanti. (500E01)",
			Code:     "500E01",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	return helpers.ReturnService{
		Message:  "OK.",
		Code:     "200S01",
		Success:  true,
		Data:     category,
		HttpCode: 200,
	}
}

func UpdateCategoryService(c *fiber.Ctx, req models.CreateCategoryReq, categoryCode string) helpers.ReturnService {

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

	type ExistingCategory struct {
		ID     uint
		UserId int
	}

	var existingCat ExistingCategory

	err := db.Table("expense_categories").
		Select("id, user_id").
		Where("id = ?", categoryCode).
		Where("user_id = ?", userId).
		Where("state = ?", 1).
		Limit(1).
		Scan(&existingCat).Error
	if err != nil {
		return helpers.ReturnService{
			Message:  "Terjadi kesalahan pada server. Silahkan coba lagi nanti. (500E01)",
			Code:     "500E01",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	if userId != existingCat.UserId {
		return helpers.ReturnService{
			Message:  "Kamu gak punya akses kesini. (401E01)",
			Code:     "401E01",
			Success:  false,
			Data:     nil,
			HttpCode: 401,
		}
	}

	if existingCat.ID < 1 {
		return helpers.ReturnService{
			Message:  "Kategori tidak ditemukan. (404E01)",
			Code:     "404E01",
			Success:  false,
			Data:     nil,
			HttpCode: 404,
		}
	}

	slugify := helpers.Slugify(req.CategoryName)

	idConv, err := strconv.Atoi(categoryCode)
	if err != nil {
		return helpers.ReturnService{
			Message:  "Invalid ID. (502E01)",
			Code:     "502E01",
			Success:  false,
			Data:     nil,
			HttpCode: 502,
		}
	}

	category := migrations.ExpenseCategory{
		ID:            uint(idConv),
		CatName:       req.CategoryName,
		CategoryCode:  slugify,
		Icon:          req.Icon,
		Color:         req.Color,
		SubCategories: req.SubCategories,
		UpdatedAt:     time.Now(),
	}

	if err := db.Table("expense_categories").
		Where("id = ?", idConv).
		Updates(map[string]interface{}{
			"cat_name":       category.CatName,
			"category_code":  category.CategoryCode,
			"icon":           category.Icon,
			"color":          category.Color,
			"sub_categories": category.SubCategories,
			"updated_at":     category.UpdatedAt,
		}).Error; err != nil {
		return helpers.ReturnService{
			Message:  "Terjadi kesalahan pada server. Silahkan coba lagi nanti. (500E01)",
			Code:     "500E01",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	return helpers.ReturnService{
		Message:  "OK.",
		Code:     "200S01",
		Success:  true,
		Data:     category,
		HttpCode: 200,
	}

}

func DeleteCategoryService(c *fiber.Ctx, categoryCode string) helpers.ReturnService {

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

	type ExistingCategory struct {
		ID     uint
		UserId int
	}

	var existingCat ExistingCategory

	err := db.Table("expense_categories").
		Select("id, user_id").
		Where("id = ?", categoryCode).
		Where("user_id = ?", userId).
		Where("state = ?", 1).
		Limit(1).
		Scan(&existingCat).Error
	if err != nil {
		return helpers.ReturnService{
			Message:  "Terjadi kesalahan pada server. Silahkan coba lagi nanti. (500E01)",
			Code:     "500E01",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	if userId != existingCat.UserId {
		return helpers.ReturnService{
			Message:  "Kamu gak punya akses kesini. (401E01)",
			Code:     "401E01",
			Success:  false,
			Data:     nil,
			HttpCode: 401,
		}
	}

	if existingCat.ID < 1 {
		return helpers.ReturnService{
			Message:  "Kategori tidak ditemukan. (404E01)",
			Code:     "404E01",
			Success:  false,
			Data:     nil,
			HttpCode: 404,
		}
	}

	idConv, err := strconv.Atoi(categoryCode)
	if err != nil {
		return helpers.ReturnService{
			Message:  "Invalid ID. (502E01)",
			Code:     "502E01",
			Success:  false,
			Data:     nil,
			HttpCode: 502,
		}
	}

	if err := db.Table("expense_categories").
		Where("id = ?", idConv).
		Updates(map[string]interface{}{
			"state": 0,
		}).Error; err != nil {
		return helpers.ReturnService{
			Message:  "Terjadi kesalahan pada server. Silahkan coba lagi nanti. (500E01)",
			Code:     "500E01",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	return helpers.ReturnService{
		Message:  "OK.",
		Code:     "200S01",
		Success:  true,
		Data:     nil,
		HttpCode: 200,
	}

}

func GetDetailCategoryService(c *fiber.Ctx, categoryId uint) helpers.ReturnService {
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

	type ExpenseData struct {
		ID            uint           `json:"id"`
		CategoryCode  string         `json:"category_code"`
		Name          string         `json:"name"`
		Icon          string         `json:"icon"`
		Color         string         `json:"color"`
		SubCategories datatypes.JSON `json:"subcategories"`
	}

	var expenseData ExpenseData

	err := db.Table("expense_categories AS ec").Select("ec.id, ec.category_code, ec.cat_name AS name, ec.icon, ec.color, ec.sub_categories").Where("id = ?", categoryId).Where("user_id = ?", userId).Where("state = ?", 1).Scan(&expenseData).Error

	if err != nil {
		return helpers.ReturnService{
			Message: "Terjadi kesalahan pada server. Silahkan coba lagi.",
			// Message:  err.Error(),
			Code:     "500E01",
			Success:  false,
			Data:     nil,
			HttpCode: 500,
		}
	}

	if expenseData.ID < 1 {
		return helpers.ReturnService{
			Message:  "Gak ada ketegori ditemukan.",
			Code:     "404E01",
			Success:  false,
			Data:     nil,
			HttpCode: 404,
		}
	}

	return helpers.ReturnService{
		Message:  "OK.",
		Code:     "200S01",
		Success:  true,
		Data:     expenseData,
		HttpCode: 200,
	}
}

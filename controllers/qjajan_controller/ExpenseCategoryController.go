package qjajancontroller

import (
	"strconv"

	"api-budgeting.smartcodex.cloud/helpers"
	"api-budgeting.smartcodex.cloud/models"
	"api-budgeting.smartcodex.cloud/services/expense"
	qjajanvalidation "api-budgeting.smartcodex.cloud/validations/qjajan_validation"
	"github.com/gofiber/fiber/v2"
)

func GetListCategories(c *fiber.Ctx) error {

	getListCategoryService := expense.ListCategories(c)

	if !getListCategoryService.Success {
		return helpers.ErrorResponse(c, getListCategoryService.HttpCode, getListCategoryService.Message)
	}

	return helpers.SuccessResponse(c, getListCategoryService.Data)
}

func CreateCategory(c *fiber.Ctx) error {
	var req qjajanvalidation.CreateCategoryValidation

	if err := c.BodyParser(&req); err != nil {
		return helpers.ErrorResponse(c, 400, err.Error())
	}

	body := c.Body()

	validateErr := helpers.ValidatePayload(body, &req)
	if validateErr != "" {
		return helpers.ErrorResponse(c, 400, validateErr)
	}

	request := models.CreateCategoryReq{
		CategoryName:  req.CategoryName,
		Icon:          req.Icon,
		Color:         req.Color,
		SubCategories: req.SubCategories,
	}

	createCategoryService := expense.CreateCategoryService(c, request)

	if !createCategoryService.Success {
		return helpers.ErrorResponse(c, createCategoryService.HttpCode, createCategoryService.Message)
	}

	return helpers.SuccessResponse(c, createCategoryService.Data)
}

func UpdateCategory(c *fiber.Ctx) error {
	var req qjajanvalidation.CreateCategoryValidation

	categoryCode := c.Params("id")

	if categoryCode == "" {
		return helpers.ErrorResponse(c, 400, "Kode kategori invalid.")
	}

	if err := c.BodyParser(&req); err != nil {
		return helpers.ErrorResponse(c, 400, err.Error())
	}

	body := c.Body()

	validateErr := helpers.ValidatePayload(body, &req)
	if validateErr != "" {
		return helpers.ErrorResponse(c, 400, validateErr)
	}

	request := models.CreateCategoryReq{
		CategoryName:  req.CategoryName,
		Icon:          req.Icon,
		Color:         req.Color,
		SubCategories: req.SubCategories,
	}

	createCategoryService := expense.UpdateCategoryService(c, request, categoryCode)

	if !createCategoryService.Success {
		return helpers.ErrorResponse(c, createCategoryService.HttpCode, createCategoryService.Message)
	}

	return helpers.SuccessResponse(c, createCategoryService.Data)
}

func DeleteCategory(c *fiber.Ctx) error {

	categoryCode := c.Params("id")

	if categoryCode == "" {
		return helpers.ErrorResponse(c, 400, "ID kategori invalid.")
	}

	deleteCategoryService := expense.DeleteCategoryService(c, categoryCode)

	if !deleteCategoryService.Success {
		return helpers.ErrorResponse(c, deleteCategoryService.HttpCode, deleteCategoryService.Message)
	}

	return helpers.SuccessResponse(c, deleteCategoryService.Data)
}

func GetDetailCategory(c *fiber.Ctx) error {

	categoryId := c.Params("id")

	categoryIdUint, _ := strconv.Atoi(categoryId)

	getDetailCategory := expense.GetDetailCategoryService(c, uint(categoryIdUint))

	if !getDetailCategory.Success {
		return helpers.ErrorResponse(c, getDetailCategory.HttpCode, getDetailCategory.Message)
	}

	return helpers.SuccessResponse(c, getDetailCategory.Data)
}

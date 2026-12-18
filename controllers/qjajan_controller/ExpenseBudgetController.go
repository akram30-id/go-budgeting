package qjajancontroller

import (
	"strconv"

	"api-budgeting.smartcodex.cloud/helpers"
	"api-budgeting.smartcodex.cloud/models"
	"api-budgeting.smartcodex.cloud/services/expense"
	qjajanvalidation "api-budgeting.smartcodex.cloud/validations/qjajan_validation"
	"github.com/gofiber/fiber/v2"
)

func CreateBudget(c *fiber.Ctx) error {

	var req qjajanvalidation.CreateBudgetValidation

	if err := c.BodyParser(&req); err != nil {
		return helpers.ErrorResponse(c, 400, err.Error())
	}

	body := c.Body()

	validateErr := helpers.ValidatePayload(body, &req)
	if validateErr != "" {
		return helpers.ErrorResponse(c, 400, validateErr)
	}

	request := models.CreateBudgetReq{
		CategoryId: req.CategoryId,
		Amount:     req.Amount,
		Month:      req.Month,
		Periode:    req.Periode,
	}

	createBudgetService := expense.CreateBudgetService(c, request)

	if !createBudgetService.Success {
		return helpers.ErrorResponse(c, createBudgetService.HttpCode, createBudgetService.Message)
	}

	return helpers.SuccessResponse(c, createBudgetService.Data)

}

func ListBudget(c *fiber.Ctx) error {

	month := c.Query("month")

	if month == "" {
		return helpers.ErrorResponse(c, 400, "Bulan pencarian tidak valid.")
	}

	listBudgetService := expense.GetBudgetList(c, month)

	if !listBudgetService.Success {
		return helpers.ErrorResponse(c, listBudgetService.HttpCode, listBudgetService.Message)
	}

	return helpers.SuccessResponse(c, listBudgetService.Data)

}

func DetailBudget(c *fiber.Ctx) error {

	budgetId := c.Params("id")

	budgetIdUint, _ := strconv.Atoi(budgetId)

	getBudgetDetailService := expense.GetBudgetDetail(c, uint(budgetIdUint))

	if !getBudgetDetailService.Success {
		return helpers.ErrorResponse(c, getBudgetDetailService.HttpCode, getBudgetDetailService.Message)
	}

	return helpers.SuccessResponse(c, getBudgetDetailService.Data)

}

func UpdateBudget(c *fiber.Ctx) error {
	budgetId := c.Params("id")

	if budgetId == "" {
		return helpers.ErrorResponse(c, 400, "ID Budget invalid.")
	}

	budgetIdUint, _ := strconv.Atoi(budgetId)

	var req qjajanvalidation.UpdateBudgetValidation

	if err := c.BodyParser(&req); err != nil {
		return helpers.ErrorResponse(c, 400, err.Error())
	}

	body := c.Body()

	validateErr := helpers.ValidatePayload(body, &req)
	if validateErr != "" {
		return helpers.ErrorResponse(c, 400, validateErr)
	}

	var amount uint

	amount = uint(req.Amount)

	updateBudgetService := expense.UpdateBudgetService(c, amount, uint(budgetIdUint))

	if !updateBudgetService.Success {
		return helpers.ErrorResponse(c, updateBudgetService.HttpCode, updateBudgetService.Message)
	}

	return helpers.SuccessResponse(c, updateBudgetService.Data)
}

func DeleteBudget(c *fiber.Ctx) error {
	budgetId := c.Params("id")

	if budgetId == "" {
		return helpers.ErrorResponse(c, 400, "ID Budget invalid.")
	}

	budgetIdUint, _ := strconv.Atoi(budgetId)

	deleteBudgetService := expense.DeleteBudgetService(c, uint(budgetIdUint))

	if !deleteBudgetService.Success {
		return helpers.ErrorResponse(c, deleteBudgetService.HttpCode, deleteBudgetService.Message)
	}

	return helpers.SuccessResponse(c, deleteBudgetService.Data)
}

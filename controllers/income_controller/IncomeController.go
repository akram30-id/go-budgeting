package incomecontroller

import (
	"api-budgeting.smartcodex.cloud/helpers"
	"api-budgeting.smartcodex.cloud/models"
	"api-budgeting.smartcodex.cloud/services/income"
	incomevalidation "api-budgeting.smartcodex.cloud/validations/income_validation"
	"github.com/gofiber/fiber/v2"
)

func ListIncomeController(c *fiber.Ctx) error {

	listIncomeService := income.ListIncomeService(c)

	if !listIncomeService.Success {
		return helpers.ErrorResponse(c, listIncomeService.HttpCode, listIncomeService.Message)
	}

	return helpers.SuccessResponse(c, listIncomeService.Data)

}

func GetDetailIncome(c *fiber.Ctx) error {

	var req incomevalidation.DetailIncomeValidation

	if err := c.QueryParser(&req); err != nil {
		return helpers.ErrorResponse(c, 400, err.Error())
	}

	if req.IncomeCode == "" {
		return helpers.ErrorResponse(c, 400, "income_code is required")
	}

	request := models.ReqIncomeDetail{
		IncomeCode: req.IncomeCode,
	}

	getDetailIncomeService := income.DetailIncomeService(request, c)

	if !getDetailIncomeService.Success {
		return helpers.ErrorResponse(c, getDetailIncomeService.HttpCode, getDetailIncomeService.Message)
	}

	return helpers.SuccessResponse(c, getDetailIncomeService.Data)
}

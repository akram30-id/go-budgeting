package qjajancontroller

import (
	"strconv"

	"api-budgeting.smartcodex.cloud/helpers"
	"api-budgeting.smartcodex.cloud/services/expense"
	qjajanvalidation "api-budgeting.smartcodex.cloud/validations/qjajan_validation"
	"github.com/gofiber/fiber/v2"
)

func CreateExpense(c *fiber.Ctx) error {
	var req qjajanvalidation.CreateExpenseValidation

	if err := c.BodyParser(&req); err != nil {
		return helpers.ErrorResponse(c, 400, err.Error())
	}

	body := c.Body()

	validateErr := helpers.ValidatePayload(body, &req)
	if validateErr != "" {
		return helpers.ErrorResponse(c, 400, validateErr)
	}

	createExpenseService := expense.CreateExpenseService(c, req)

	if !createExpenseService.Success {
		return helpers.ErrorResponse(c, createExpenseService.HttpCode, createExpenseService.Message)
	}

	return helpers.SuccessResponse(c, createExpenseService.Data)
}

func ListExpense(c *fiber.Ctx) error {

	keywords := c.Query("keywords")

	month := c.Query("month")

	if month == "" {
		return helpers.ErrorResponse(c, 400, "Bulan tidak boleh kosong.")
	}

	page := c.Query("page")

	if page == "" {
		page = "1"
	}

	pageInt, _ := strconv.Atoi(page)

	category := c.Query("category_id")

	if category == "" {
		category = "0"
	}

	categoryInt, _ := strconv.Atoi(category)

	account := c.Query("account_id")

	if account == "" {
		account = "0"
	}

	accountInt, _ := strconv.Atoi(account)

	paymentMethod := c.Query("payment_method")

	getListExpenseService := expense.GetListExpenseService(c, month, pageInt, keywords, uint(categoryInt), uint(accountInt), paymentMethod)

	if !getListExpenseService.Success {
		return helpers.ErrorResponse(c, getListExpenseService.HttpCode, getListExpenseService.Message)
	}

	return helpers.SuccessResponse(c, getListExpenseService.Data)

}

func GetDetailExpense(c *fiber.Ctx) error {

	expenseId := c.Params("id")

	if expenseId == "" {
		return helpers.ErrorResponse(c, 400, "ID tidak boleh kosong.")
	}

	expenseIdUint, _ := strconv.Atoi(expenseId)

	getDetailExpenseService := expense.GetDetailExpenseService(c, uint(expenseIdUint))

	if !getDetailExpenseService.Success {
		return helpers.ErrorResponse(c, getDetailExpenseService.HttpCode, getDetailExpenseService.Message)
	}

	return helpers.SuccessResponse(c, getDetailExpenseService.Data)

}

func UpdateExpense(c *fiber.Ctx) error {

	expenseId := c.Params("id")

	if expenseId == "" {
		return helpers.ErrorResponse(c, 400, "ID tidak boleh kosong.")
	}

	expenseIdUint, _ := strconv.Atoi(expenseId)

	body := c.Body()

	var req qjajanvalidation.UpdateExpenseValidation

	if err := c.BodyParser(&req); err != nil {
		return helpers.ErrorResponse(c, 400, err.Error())
	}

	validateErr := helpers.ValidatePayload(body, &req)
	if validateErr != "" {
		return helpers.ErrorResponse(c, 400, validateErr)
	}

	updateExpnseService := expense.UpdateExpenseService(c, uint(expenseIdUint), req)

	if !updateExpnseService.Success {
		return helpers.ErrorResponse(c, updateExpnseService.HttpCode, updateExpnseService.Message)
	}

	return helpers.SuccessResponse(c, updateExpnseService.Data)

}

func DeleteExpense(c *fiber.Ctx) error {

	expenseId := c.Params("id")

	if expenseId == "" {
		return helpers.ErrorResponse(c, 400, "ID tidak boleh kosong.")
	}

	expenseIdUint, _ := strconv.Atoi(expenseId)

	deleteExpnseService := expense.DeleteExpenseService(c, uint(expenseIdUint))

	if !deleteExpnseService.Success {
		return helpers.ErrorResponse(c, deleteExpnseService.HttpCode, deleteExpnseService.Message)
	}

	return helpers.SuccessResponse(c, deleteExpnseService.Data)

}

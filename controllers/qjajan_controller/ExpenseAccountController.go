package qjajancontroller

import (
	"strconv"
	"time"

	"api-budgeting.smartcodex.cloud/helpers"
	"api-budgeting.smartcodex.cloud/models"
	"api-budgeting.smartcodex.cloud/services/expense"
	qjajanvalidation "api-budgeting.smartcodex.cloud/validations/qjajan_validation"
	"github.com/gofiber/fiber/v2"
)

func CreateAccountTransfer(c *fiber.Ctx) error {
	var req qjajanvalidation.AccountTransferValidation
	if validateErr := helpers.ValidatePayload(c.Body(), &req); validateErr != "" {
		return helpers.ErrorResponse(c, 400, validateErr)
	}

	transferDate, err := time.Parse("2006-01-02", req.TransferDate)
	if err != nil || transferDate.Format("2006-01-02") != req.TransferDate {
		return helpers.ErrorResponse(c, 400, "transfer_date must use YYYY-MM-DD format.")
	}

	if req.OriginAccount == req.DestinationAccount {
		return helpers.ErrorResponse(c, 400, "origin_account and destination_account must be different.")
	}

	transferService := expense.CreateAccountTransferService(c, req, transferDate)
	if !transferService.Success {
		return helpers.ErrorResponse(c, transferService.HttpCode, transferService.Message)
	}
	return helpers.SuccessResponse(c, transferService.Data)
}

func CreateAccount(c *fiber.Ctx) error {

	var req qjajanvalidation.CreateAccountValidation

	if err := c.BodyParser(&req); err != nil {
		return helpers.ErrorResponse(c, 400, err.Error())
	}

	body := c.Body()

	validateErr := helpers.ValidatePayload(body, &req)
	if validateErr != "" {
		return helpers.ErrorResponse(c, 400, validateErr)
	}

	request := models.QjCreateAccountReq{
		AccountName: req.AccountName,
		AccountType: req.AccountType,
		Balance:     req.Balance,
		Icon:        req.Icon,
	}

	createAccountService := expense.CreateAccountService(c, &request)

	if !createAccountService.Success {
		return helpers.ErrorResponse(c, createAccountService.HttpCode, createAccountService.Message)
	}

	return helpers.SuccessResponse(c, createAccountService.Data)

}

func ListAccount(c *fiber.Ctx) error {

	listAccountService := expense.GetListAccountService(c)

	if !listAccountService.Success {
		return helpers.ErrorResponse(c, listAccountService.HttpCode, listAccountService.Message)
	}

	return helpers.SuccessResponse(c, listAccountService.Data)
}

func UpdateAccount(c *fiber.Ctx) error {

	accountId := c.Params("id")

	if accountId == "" {
		return helpers.ErrorResponse(c, 400, "Invalid Account ID.")
	}

	accountIdInt, err := strconv.Atoi(accountId)
	if err != nil {
		return helpers.ErrorResponse(c, 400, err.Error())
	}
	accountIdUint := uint(accountIdInt)

	var req qjajanvalidation.CreateAccountValidation

	if err := c.BodyParser(&req); err != nil {
		return helpers.ErrorResponse(c, 400, err.Error())
	}

	body := c.Body()

	validateErr := helpers.ValidatePayload(body, &req)
	if validateErr != "" {
		return helpers.ErrorResponse(c, 400, validateErr)
	}

	request := models.QjCreateAccountReq{
		AccountName: req.AccountName,
		AccountType: req.AccountType,
		Balance:     req.Balance,
		Icon:        req.Icon,
	}

	updateAccountService := expense.UpdateAccountService(c, &request, accountIdUint)

	if !updateAccountService.Success {
		return helpers.ErrorResponse(c, updateAccountService.HttpCode, updateAccountService.Message)
	}

	return helpers.SuccessResponse(c, updateAccountService.Data)

}

func DeleteAccount(c *fiber.Ctx) error {

	accountId := c.Params("id")

	if accountId == "" {
		return helpers.ErrorResponse(c, 400, "Invalid Account ID.")
	}

	accountIdInt, err := strconv.Atoi(accountId)
	if err != nil {
		return helpers.ErrorResponse(c, 400, err.Error())
	}
	accountIdUint := uint(accountIdInt)

	deleteAccountService := expense.DeleteAccountService(c, accountIdUint)

	if !deleteAccountService.Success {
		return helpers.ErrorResponse(c, deleteAccountService.HttpCode, deleteAccountService.Message)
	}

	return helpers.SuccessResponse(c, deleteAccountService.Data)

}

package qjajancontroller

import (
	"mime/multipart"

	"api-budgeting.smartcodex.cloud/helpers"
	"api-budgeting.smartcodex.cloud/services/expense"
	"github.com/gofiber/fiber/v2"
)

func ScanReceipt(c *fiber.Ctx) error {
	userID, ok := c.Locals("userId").(int)
	if !ok {
		return helpers.ErrorResponse(c, fiber.StatusInternalServerError, "Gagal mendapatkan informasi user.")
	}

	file, formErr := c.FormFile("file")
	if formErr != nil && int64(c.Request().Header.ContentLength()) > 10*1024*1024+64*1024 {
		file = &multipart.FileHeader{Size: 10*1024*1024 + 1}
	}
	result, scanErr := expense.ScanReceiptService(c.UserContext(), userID, file)
	if scanErr != nil {
		return helpers.ErrorResponse(c, scanErr.HTTPStatus, scanErr.Message)
	}

	return helpers.SuccessResponse(c, result)
}

package qjajancontroller

import (
	"io"

	"api-budgeting.smartcodex.cloud/helpers"
	"api-budgeting.smartcodex.cloud/services/profilephoto"
	"github.com/gofiber/fiber/v2"
)

const maxProfilePhotoSize = 2 * 1024 * 1024

func GetProfilePhoto(c *fiber.Ctx) error {
	result := profilephoto.GetProfilePhoto(c)
	if !result.Success {
		return helpers.ErrorResponse(c, result.HttpCode, result.Message)
	}
	return helpers.SuccessResponse(c, result.Data)
}

func UploadProfilePhoto(c *fiber.Ctx) error {
	fileHeader, err := c.FormFile("photo")
	if err != nil {
		return helpers.ErrorResponse(c, fiber.StatusBadRequest, "Field photo wajib diisi.")
	}
	if fileHeader.Size > maxProfilePhotoSize {
		return helpers.ErrorResponse(c, fiber.StatusRequestEntityTooLarge, "Ukuran foto maksimal 2 MB.")
	}

	file, err := fileHeader.Open()
	if err != nil {
		return helpers.ErrorResponse(c, fiber.StatusBadRequest, "File foto tidak dapat dibaca.")
	}
	data, readErr := io.ReadAll(io.LimitReader(file, maxProfilePhotoSize+1))
	closeErr := file.Close()
	if readErr != nil || closeErr != nil {
		return helpers.ErrorResponse(c, fiber.StatusBadRequest, "File foto tidak dapat dibaca.")
	}
	if len(data) > maxProfilePhotoSize {
		return helpers.ErrorResponse(c, fiber.StatusRequestEntityTooLarge, "Ukuran foto maksimal 2 MB.")
	}

	result := profilephoto.UploadProfilePhoto(c, data)
	if !result.Success {
		return helpers.ErrorResponse(c, result.HttpCode, result.Message)
	}
	return helpers.SuccessResponse(c, result.Data)
}

func DeleteProfilePhoto(c *fiber.Ctx) error {
	result := profilephoto.DeleteProfilePhoto(c)
	if !result.Success {
		return helpers.ErrorResponse(c, result.HttpCode, result.Message)
	}
	return helpers.SuccessResponse(c, nil)
}

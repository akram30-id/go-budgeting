package debt

import (
	"api-budgeting.smartcodex.cloud/config"
	"api-budgeting.smartcodex.cloud/helpers"
	"api-budgeting.smartcodex.cloud/models"
	"github.com/gofiber/fiber/v2"
)

func ListVendors(c *fiber.Ctx) helpers.ReturnService {

	userIdAny := c.Locals("userId")

	userId, ok := userIdAny.(int)
	if !ok {
		return helpers.ReturnService{
			Message:  "Invalid user context.",
			Code:     "401A01",
			Success:  false,
			HttpCode: 401,
		}
	}

	db := config.DB.WithContext(c.Context())

	type VendorData struct {
		VendorName  string `json:"vendor_name"`
		VendorCode  string `json:"vendor_code"`
		Description string `json:"description"`
		ContactName string `json:"contact_name"`
		Phone       string `json:"phone"`
		State       int    `json:"state"`
	}

	vendorData := []VendorData{}

	if err := db.
		Model(&models.DebtVendor{}).
		Select("vendor_name", "vendor_code", "description", "contact_name", "phone", "state").
		Where("user_id = ?", userId).
		Scan(&vendorData).Error; err != nil {
		return helpers.ReturnService{
			Message:  "Failed to get Vendors.",
			Code:     "500G00",
			Success:  false,
			HttpCode: 500,
		}
	}

	return helpers.ReturnService{
		Message:  "Success",
		Code:     "200F01",
		Data:     vendorData,
		HttpCode: 200,
		Success:  true,
	}

}

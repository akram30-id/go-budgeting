package qjajanvalidation

import "gorm.io/datatypes"

type CreateCategoryValidation struct {
	CategoryName  string         `json:"category_name" validate:"required,max=50"`
	Icon          string         `json:"icon" validate:"required"`
	Color         string         `json:"color" validate:"required,max=10"`
	SubCategories datatypes.JSON `json:"sub_categories"`
}

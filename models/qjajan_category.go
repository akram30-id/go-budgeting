package models

import "gorm.io/datatypes"

type CreateCategoryReq struct {
	CategoryName  string         `json:"category_name"`
	Icon          string         `json:"icon"`
	Color         string         `json:"color"`
	SubCategories datatypes.JSON `json:"sub_categories"`
}

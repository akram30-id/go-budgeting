package migrations

import "gorm.io/gorm"

type UserProfilePhoto struct {
	ProfilePhoto *string `gorm:"type:varchar(255)"`
}

func (UserProfilePhoto) TableName() string {
	return "users"
}

func EnsureUserProfilePhoto(db *gorm.DB) error {
	migrator := db.Migrator()
	if migrator.HasColumn(&UserProfilePhoto{}, "ProfilePhoto") {
		return nil
	}
	return migrator.AddColumn(&UserProfilePhoto{}, "ProfilePhoto")
}

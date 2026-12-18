package profilephoto

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"

	"api-budgeting.smartcodex.cloud/config"
	"api-budgeting.smartcodex.cloud/helpers"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func GetProfilePhoto(c *fiber.Ctx) helpers.ReturnService {
	userID, ok := c.Locals("userId").(int)
	if !ok || userID <= 0 {
		return profilePhotoError(500, "Gagal mendapatkan informasi user.")
	}

	var user struct {
		ID           int
		ProfilePhoto sql.NullString
	}
	result := config.DB.Table("users").
		Select("id", "profile_photo").
		Where("id = ?", userID).
		Take(&user)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return profilePhotoError(404, "User tidak ditemukan.")
		}
		return profilePhotoError(500, "Gagal mengambil data user.")
	}

	var photoURL any
	if user.ProfilePhoto.Valid && user.ProfilePhoto.String != "" &&
		filepath.Base(user.ProfilePhoto.String) == user.ProfilePhoto.String &&
		!strings.ContainsAny(user.ProfilePhoto.String, `/\\`) &&
		user.ProfilePhoto.String != "." && user.ProfilePhoto.String != ".." {
		photoURL = config.ProfilePhotoURL(user.ProfilePhoto.String)
	}

	return helpers.ReturnService{
		Success:  true,
		HttpCode: fiber.StatusOK,
		Data: map[string]any{
			"profile_photo": photoURL,
		},
	}
}

func UploadProfilePhoto(c *fiber.Ctx, data []byte) helpers.ReturnService {
	userID, ok := c.Locals("userId").(int)
	if !ok || userID <= 0 {
		return profilePhotoError(500, "Gagal mendapatkan informasi user.")
	}

	extension, err := validateImage(data)
	if err != nil {
		return profilePhotoError(400, err.Error())
	}

	var user struct {
		ID           int
		ProfilePhoto sql.NullString
	}
	result := config.DB.Table("users").
		Select("id", "profile_photo").
		Where("id = ?", userID).
		Take(&user)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return profilePhotoError(404, "User tidak ditemukan.")
		}
		return profilePhotoError(500, "Gagal mengambil data user.")
	}

	if err := os.MkdirAll(config.ProfilePhotoStorageDir(), 0750); err != nil {
		return profilePhotoError(500, "Gagal menyimpan foto profil.")
	}

	fileName, err := newPhotoFileName(extension)
	if err != nil {
		return profilePhotoError(500, "Gagal menyimpan foto profil.")
	}
	filePath := filepath.Join(config.ProfilePhotoStorageDir(), fileName)
	if err := os.WriteFile(filePath, data, 0600); err != nil {
		return profilePhotoError(500, "Gagal menyimpan foto profil.")
	}

	updated := config.DB.Table("users").
		Where("id = ?", userID).
		Update("profile_photo", fileName)
	if updated.Error != nil || updated.RowsAffected != 1 {
		if err := os.Remove(filePath); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("failed to remove unreferenced profile photo %q: %v", filePath, err)
		}
		return profilePhotoError(500, "Gagal memperbarui foto profil.")
	}

	if user.ProfilePhoto.Valid {
		if err := removeManagedPhoto(user.ProfilePhoto.String); err != nil {
			log.Printf("failed to remove old profile photo %q: %v", user.ProfilePhoto.String, err)
		}
	}

	return helpers.ReturnService{
		Success:  true,
		HttpCode: fiber.StatusOK,
		Data: map[string]string{
			"profile_photo": config.ProfilePhotoURL(fileName),
		},
	}
}

func DeleteProfilePhoto(c *fiber.Ctx) helpers.ReturnService {
	userID, ok := c.Locals("userId").(int)
	if !ok || userID <= 0 {
		return profilePhotoError(500, "Gagal mendapatkan informasi user.")
	}

	var user struct {
		ID           int
		ProfilePhoto sql.NullString
	}
	result := config.DB.Table("users").
		Select("id", "profile_photo").
		Where("id = ?", userID).
		Take(&user)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return profilePhotoError(404, "User tidak ditemukan.")
		}
		return profilePhotoError(500, "Gagal mengambil data user.")
	}

	if !user.ProfilePhoto.Valid || user.ProfilePhoto.String == "" {
		return helpers.ReturnService{Success: true, HttpCode: fiber.StatusOK}
	}

	if err := removeManagedPhoto(user.ProfilePhoto.String); err != nil {
		log.Printf("failed to remove profile photo %q: %v", user.ProfilePhoto.String, err)
		return profilePhotoError(500, "Gagal menghapus foto profil.")
	}

	updated := config.DB.Table("users").
		Where("id = ?", userID).
		Update("profile_photo", nil)
	if updated.Error != nil || updated.RowsAffected != 1 {
		return profilePhotoError(500, "Gagal menghapus foto profil.")
	}

	return helpers.ReturnService{Success: true, HttpCode: fiber.StatusOK}
}

func newPhotoFileName(extension string) (string, error) {
	var randomBytes [16]byte
	if _, err := rand.Read(randomBytes[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(randomBytes[:]) + extension, nil
}

func removeManagedPhoto(fileName string) error {
	if fileName == "" || filepath.Base(fileName) != fileName || fileName == "." || fileName == ".." {
		return errors.New("invalid profile photo reference")
	}
	filePath := filepath.Join(config.ProfilePhotoStorageDir(), fileName)
	if err := os.Remove(filePath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func profilePhotoError(httpCode int, message string) helpers.ReturnService {
	return helpers.ReturnService{
		Success:  false,
		HttpCode: httpCode,
		Message:  message,
	}
}

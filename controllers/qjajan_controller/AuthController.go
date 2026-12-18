package qjajancontroller

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/mail"
	"strconv"
	"strings"
	"time"

	"api-budgeting.smartcodex.cloud/config"
	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Remember bool   `json:"remember_me"`
}

type LoginUser struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	RoleID   int    `json:"role_id"`
	Password string `json:"-"`
}

type PersonalAccessToken struct {
	ID            uint       `gorm:"primaryKey"`
	TokenableType string     `gorm:"column:tokenable_type"`
	TokenableID   int        `gorm:"column:tokenable_id"`
	Name          string     `gorm:"column:name"`
	Token         string     `gorm:"column:token"`
	Abilities     string     `gorm:"column:abilities"`
	ExpiresAt     *time.Time `gorm:"column:expires_at"`
	CreatedAt     time.Time  `gorm:"column:created_at"`
	UpdatedAt     time.Time  `gorm:"column:updated_at"`
}

func (PersonalAccessToken) TableName() string {
	return "personal_access_tokens"
}

func Login(c *fiber.Ctx) error {
	var req LoginRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(422).JSON(fiber.Map{
			"success": false,
			"message": "Request body tidak valid.",
		})
	}

	// Laravel validation equivalent
	req.Email = strings.TrimSpace(req.Email)

	if req.Email == "" {
		return c.Status(422).JSON(fiber.Map{
			"success": false,
			"message": "Email wajib diisi.",
		})
	}

	addr, err := mail.ParseAddress(req.Email)
	if err != nil || addr.Address != req.Email {
		return c.Status(422).JSON(fiber.Map{
			"success": false,
			"message": "Format email tidak valid.",
		})
	}

	if req.Password == "" {
		return c.Status(422).JSON(fiber.Map{
			"success": false,
			"message": "Password wajib diisi.",
		})
	}

	db := config.DB

	var user LoginUser

	err = db.Raw(`
		SELECT id, name, email, role_id, password
		FROM users
		WHERE email = ?
		LIMIT 1
	`, req.Email).Scan(&user).Error

	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Internal server error.",
		})
	}

	// Generic authentication failure
	if user.ID == 0 {
		return c.Status(401).JSON(fiber.Map{
			"success": false,
			"message": "Email atau password salah.",
		})
	}

	// Equivalent to Laravel Hash::check()
	if bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(req.Password),
	) != nil {
		return c.Status(401).JSON(fiber.Map{
			"success": false,
			"message": "Email atau password salah.",
		})
	}

	// Generate random token secret
	randomBytes := make([]byte, 32)

	if _, err := rand.Read(randomBytes); err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Failed to generate access token.",
		})
	}

	plainToken := base64.RawURLEncoding.EncodeToString(randomBytes)

	// Sanctum-compatible token hash
	hash := sha256.Sum256([]byte(plainToken))
	hashedToken := hex.EncodeToString(hash[:])

	// Remember Me expiration
	expiry := time.Now().Add(24 * time.Hour)

	if req.Remember {
		expiry = time.Now().Add(30 * 24 * time.Hour)
	}

	expiry = expiry.UTC()

	abilities, _ := json.Marshal([]string{"*"})

	tokenData := PersonalAccessToken{
		TokenableType: "App\\Models\\User",
		TokenableID:   user.ID,
		Name:          "api-token",
		Token:         hashedToken,
		Abilities:     string(abilities),
		ExpiresAt:     &expiry,
	}

	// Insert token atomically; no deletion of other sessions.
	err = db.Create(&tokenData).Error
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Failed to create access token.",
		})
	}

	// Sanctum plainTextToken format: ID|secret
	accessToken := strconv.FormatUint(uint64(tokenData.ID), 10) + "|" + plainToken

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Login berhasil.",
		"token":   accessToken,
		"user": fiber.Map{
			"id":      user.ID,
			"name":    user.Name,
			"email":   user.Email,
			"role_id": user.RoleID,
		},
	})
}

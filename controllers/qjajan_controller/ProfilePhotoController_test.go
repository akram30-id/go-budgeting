package qjajancontroller

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"api-budgeting.smartcodex.cloud/config"
	"api-budgeting.smartcodex.cloud/middleware"
	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestGetProfilePhotoReturnsAuthenticatedUsersPhoto(t *testing.T) {
	testGetProfilePhoto(t, "avatar.webp", "https://api.example.test/storage/profile/avatar.webp")
}

func TestGetProfilePhotoReturnsNullWhenPhotoIsMissing(t *testing.T) {
	testGetProfilePhoto(t, nil, nil)
}

func TestGetProfilePhotoRequiresAuthentication(t *testing.T) {
	app := fiber.New()
	app.Get("/", middleware.ApiAuth, GetProfilePhoto)

	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/", nil))
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", response.StatusCode, fiber.StatusUnauthorized)
	}
}

func testGetProfilePhoto(t *testing.T, photo any, expectedPhoto any) {
	t.Helper()
	t.Setenv("APP_HOST", "https://api.example.test")
	t.Setenv("APP_PORT", "")

	var queriedUserID int64
	sqlDB := sql.OpenDB(profilePhotoConnector{photo: photo, queriedUserID: &queriedUserID})
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB, PreferSimpleProtocol: true}), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		t.Fatal(err)
	}
	previousDB := config.DB
	config.DB = db
	t.Cleanup(func() {
		config.DB = previousDB
		if err := sqlDB.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})

	app := fiber.New()
	app.Get("/profile/photo", func(c *fiber.Ctx) error {
		c.Locals("userId", 42)
		return GetProfilePhoto(c)
	})
	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/profile/photo?user_id=99", nil))
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != fiber.StatusOK {
		t.Fatalf("status = %d, want %d", response.StatusCode, fiber.StatusOK)
	}
	var payload struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
		Data    struct {
			ProfilePhoto any `json:"profile_photo"`
		} `json:"data"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if !payload.Success || payload.Message != "success" {
		t.Fatalf("response = %+v, want successful API response", payload)
	}
	if payload.Data.ProfilePhoto != expectedPhoto {
		t.Fatalf("profile_photo = %#v, want %#v", payload.Data.ProfilePhoto, expectedPhoto)
	}
	if queriedUserID != 42 {
		t.Fatalf("queried user ID = %d, want authenticated user ID 42", queriedUserID)
	}
}

type profilePhotoConnector struct {
	photo         any
	queriedUserID *int64
}

func (connector profilePhotoConnector) Connect(context.Context) (driver.Conn, error) {
	return profilePhotoConn(connector), nil
}

func (profilePhotoConnector) Driver() driver.Driver {
	return profilePhotoDriver{}
}

type profilePhotoDriver struct{}

func (profilePhotoDriver) Open(string) (driver.Conn, error) {
	return nil, errors.New("unexpected Open call")
}

type profilePhotoConn profilePhotoConnector

func (profilePhotoConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("unexpected Prepare call")
}

func (profilePhotoConn) Close() error {
	return nil
}

func (profilePhotoConn) Begin() (driver.Tx, error) {
	return nil, errors.New("unexpected Begin call")
}

func (conn profilePhotoConn) QueryContext(_ context.Context, _ string, args []driver.NamedValue) (driver.Rows, error) {
	if len(args) == 0 {
		return nil, errors.New("expected authenticated user ID query argument")
	}
	switch userID := args[0].Value.(type) {
	case int64:
		*conn.queriedUserID = userID
	case int:
		*conn.queriedUserID = int64(userID)
	default:
		return nil, errors.New("unexpected authenticated user ID type")
	}
	return &profilePhotoRows{photo: conn.photo}, nil
}

type profilePhotoRows struct {
	photo any
	done  bool
}

func (*profilePhotoRows) Columns() []string {
	return []string{"id", "profile_photo"}
}

func (*profilePhotoRows) Close() error {
	return nil
}

func (rows *profilePhotoRows) Next(values []driver.Value) error {
	if rows.done {
		return io.EOF
	}
	rows.done = true
	values[0] = int64(42)
	values[1] = rows.photo
	return nil
}

func TestUploadProfilePhotoRequiresPhoto(t *testing.T) {
	app := fiber.New()
	app.Put("/", UploadProfilePhoto)

	request := httptest.NewRequest(http.MethodPut, "/", nil)
	request.Header.Set(fiber.HeaderContentType, "multipart/form-data; boundary=missing")
	response, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.StatusCode, fiber.StatusBadRequest)
	}
}

func TestUploadProfilePhotoRejectsOversizedFile(t *testing.T) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	file, err := writer.CreateFormFile("photo", "large.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write(make([]byte, maxProfilePhotoSize+1)); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	app := fiber.New()
	app.Put("/", UploadProfilePhoto)
	request := httptest.NewRequest(http.MethodPut, "/", &body)
	request.Header.Set(fiber.HeaderContentType, writer.FormDataContentType())
	response, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != fiber.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", response.StatusCode, fiber.StatusRequestEntityTooLarge)
	}
}

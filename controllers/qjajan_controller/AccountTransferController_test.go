package qjajancontroller

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestCreateAccountTransferRejectsInvalidRequests(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "missing required fields",
			body: `{"origin_account":1}`,
		},
		{
			name: "non-positive amount",
			body: `{"origin_account":1,"destination_account":2,"amount":0,"transfer_date":"2026-11-04"}`,
		},
		{
			name: "fractional amount",
			body: `{"origin_account":1,"destination_account":2,"amount":1.5,"transfer_date":"2026-11-04"}`,
		},
		{
			name: "invalid date",
			body: `{"origin_account":1,"destination_account":2,"amount":1,"transfer_date":"2026-02-30"}`,
		},
		{
			name: "non-padded date",
			body: `{"origin_account":1,"destination_account":2,"amount":1,"transfer_date":"2026-1-04"}`,
		},
		{
			name: "same account",
			body: `{"origin_account":1,"destination_account":1,"amount":1,"transfer_date":"2026-11-04"}`,
		},
		{
			name: "notes exceed limit",
			body: `{"origin_account":1,"destination_account":2,"amount":1,"transfer_date":"2026-11-04","notes":"` + strings.Repeat("x", 201) + `"}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			app := fiber.New()
			app.Post("/api/account-transfer", CreateAccountTransfer)

			request := httptest.NewRequest("POST", "/api/account-transfer", strings.NewReader(test.body))
			request.Header.Set("Content-Type", "application/json")
			response, err := app.Test(request)
			if err != nil {
				t.Fatal(err)
			}
			if response.StatusCode != fiber.StatusBadRequest {
				t.Fatalf("status = %d, want %d", response.StatusCode, fiber.StatusBadRequest)
			}
		})
	}
}

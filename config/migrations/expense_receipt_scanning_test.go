package migrations

import (
	"sync"
	"testing"

	"gorm.io/gorm/schema"
)

func TestExpenseReceiptScanningSchemas(t *testing.T) {
	tests := []struct {
		name       string
		model      interface{}
		table      string
		fields     []string
		indexNames []string
	}{
		{
			name:  "upload logs",
			model: &ExpenseUploadLog{},
			table: "expense_upload_logs",
			fields: []string{
				"id", "user_id", "original_filename", "original_size", "compressed_size",
				"mime_type", "status", "error_message", "created_at", "updated_at",
			},
			indexNames: []string{"idx_eul_user_created"},
		},
		{
			name:       "user subscriptions",
			model:      &ExpenseUserSubscription{},
			table:      "expense_user_subscriptions",
			fields:     []string{"id", "user_id", "usage_limit", "created_at", "updated_at"},
			indexNames: []string{"uidx_eus_user"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			parsed, err := schema.Parse(test.model, &sync.Map{}, schema.NamingStrategy{})
			if err != nil {
				t.Fatal(err)
			}
			if parsed.Table != test.table {
				t.Fatalf("table = %q, want %q", parsed.Table, test.table)
			}
			for _, name := range test.fields {
				if parsed.FieldsByDBName[name] == nil {
					t.Errorf("missing field %q", name)
				}
			}
			indexes := parsed.ParseIndexes()
			for _, expected := range test.indexNames {
				found := false
				for _, index := range indexes {
					if index.Name == expected {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("missing index %q", expected)
				}
			}
		})
	}
}

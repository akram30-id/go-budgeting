package migrations

import (
	"sync"
	"testing"

	"gorm.io/gorm/schema"
)

func TestExpenseAccountHistorySchema(t *testing.T) {
	parsed, err := schema.Parse(&ExpenseAccountHistory{}, &sync.Map{}, schema.NamingStrategy{})
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Table != "expense_account_histories" {
		t.Fatalf("unexpected table name %q", parsed.Table)
	}

	for _, field := range []string{
		"id",
		"user_id",
		"origin_account",
		"destination_account",
		"amount",
		"transfer_date",
		"notes",
		"created_at",
		"updated_at",
	} {
		if parsed.FieldsByDBName[field] == nil {
			t.Errorf("missing database field %q", field)
		}
	}

	if parsed.FieldsByDBName["transfer_date"].DataType != "date" {
		t.Errorf("transfer_date type = %q, want date", parsed.FieldsByDBName["transfer_date"].DataType)
	}
	for _, name := range []string{"Origin", "Destination"} {
		relation := parsed.Relationships.Relations[name]
		if relation == nil {
			t.Fatalf("account foreign-key relationship %q was not parsed", name)
		}
		constraint := relation.ParseConstraint()
		if constraint == nil {
			t.Fatalf("account foreign-key constraint %q was not parsed", name)
		}
		if constraint.OnDelete != "RESTRICT" || constraint.OnUpdate != "RESTRICT" {
			t.Errorf("%s constraint actions = delete %q, update %q; want RESTRICT", name, constraint.OnDelete, constraint.OnUpdate)
		}
	}

	indexes := parsed.ParseIndexes()
	for _, name := range []string{
		"idx_eah_user_transfer_date",
		"idx_eah_origin_transfer_date",
		"idx_eah_destination_transfer_date",
	} {
		found := false
		for _, index := range indexes {
			if index.Name == name {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("missing history index %q", name)
		}
	}
}

package quebec_test

import (
	"context"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/schema"

	"github.com/jeffersongoncalves/laravel-go-privacy"
	"github.com/jeffersongoncalves/laravel-go-quebec"
)

func newApp(t *testing.T, env map[string]string) context.Context {
	t.Helper()
	env["APP_KEY"] = "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	env["DATABASE_URL"] = "sqlite::memory:"
	ctx := laraveltest.New(t, laravel.Options{
		Drivers: []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{quebec.New(func(cfg *privacy.Config) {
			cfg.Models = []privacy.Model{{Name: "Customer", Table: "customers", Fields: []privacy.Field{
				quebec.Describe(privacy.Field{Column: "email", Anonymize: privacy.Hash}, quebec.Details{Purpose: "billing", OutsideQuebec: true}),
				quebec.Describe(privacy.Field{Column: "location"}, quebec.Details{Category: quebec.Sensitive, Profiling: true}),
			}}}
		})},
	}, laraveltest.Env(env), laraveltest.RefreshDatabase).Context()
	if err := schema.Create(ctx, "customers", func(t *schema.Blueprint) {
		t.ID()
		t.String("email").Nullable()
		t.String("location").Nullable()
	}); err != nil {
		t.Fatal(err)
	}
	return ctx
}

func TestInventoryHasLaw25Details(t *testing.T) {
	rows := privacy.From(newApp(t, map[string]string{})).Inventory()
	if len(rows) != 2 {
		t.Fatalf("rows = %v", rows)
	}
	if rows[0]["purpose"] != "billing" || rows[0]["outside_quebec"] != "true" || rows[0]["category"] != "" || rows[0]["profiling"] != "" {
		t.Errorf("email = %v", rows[0])
	}
	if rows[1]["category"] != "sensitive" || rows[1]["profiling"] != "true" {
		t.Errorf("location = %v", rows[1])
	}
}

func anonymized(t *testing.T, env map[string]string) any {
	t.Helper()
	ctx := newApp(t, env)
	id, err := db.Table("customers").InsertGetID(ctx, db.Values{"email": "ana@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := privacy.From(ctx).Anonymize(ctx, "Customer", id); err != nil {
		t.Fatal(err)
	}
	row, err := db.Table("customers").Where("id", "=", id).Pluck[string](ctx, "email")
	if err != nil || len(row) != 1 {
		t.Fatal(row, err)
	}
	return row[0]
}

func TestQuebecHashKey(t *testing.T) {
	if got := anonymized(t, map[string]string{"QUEBEC_HASH_KEY": "qc-key", "PRIVACY_HASH_KEY": "other"}); got != privacy.Hash.Apply("ana@example.com", "qc-key") {
		t.Errorf("email = %v, want the QUEBEC_HASH_KEY hash", got)
	}
	if got := anonymized(t, map[string]string{"PRIVACY_HASH_KEY": "other"}); got != privacy.Hash.Apply("ana@example.com", "other") {
		t.Errorf("email = %v, want the PRIVACY_HASH_KEY fallback", got)
	}
}

package storage

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"github.com/marg30/kindle-to-anki/internal/dictionary"
	_ "modernc.org/sqlite"
)

func newTestStore(t *testing.T) (*sql.DB, *SQLiteStore) {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	if err := Migrate(context.Background(), db); err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}
	return db, NewSQLiteStore(db)
}

func TestSQLiteStoreDefinitionRoundTrip(t *testing.T) {
	_, store := newTestStore(t)
	ctx := context.Background()
	want := dictionary.Definition{
		Word: "Haus", Meaning: "Gebäude zum Wohnen", PartOfSpeech: "Substantiv", Article: "das",
	}
	if err := store.SaveDefinition(ctx, "Haus", want); err != nil {
		t.Fatalf("SaveDefinition() error = %v", err)
	}
	got, err := store.GetDefinition(ctx, "Haus")
	if err != nil {
		t.Fatalf("GetDefinition() error = %v", err)
	}
	if *got != want {
		t.Errorf("GetDefinition() = %#v, want %#v", *got, want)
	}
}

func TestSQLiteStoreDefinitionNotFound(t *testing.T) {
	_, store := newTestStore(t)
	_, err := store.GetDefinition(context.Background(), "unknown")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetDefinition() error = %v, want ErrNotFound", err)
	}
}

func TestSQLiteStoreTranslationRoundTrip(t *testing.T) {
	_, store := newTestStore(t)
	ctx := context.Background()
	if err := store.SaveTranslation(ctx, "Haus", "de", "es", "casa"); err != nil {
		t.Fatalf("SaveTranslation() error = %v", err)
	}
	got, err := store.GetTranslation(ctx, "Haus", "de", "es")
	if err != nil {
		t.Fatalf("GetTranslation() error = %v", err)
	}
	if got != "casa" {
		t.Errorf("GetTranslation() = %q, want casa", got)
	}
}

func TestMigrateIsIdempotent(t *testing.T) {
	db, _ := newTestStore(t)
	if err := Migrate(context.Background(), db); err != nil {
		t.Fatalf("second Migrate() error = %v", err)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&count); err != nil {
		t.Fatalf("count migrations: %v", err)
	}
	if count != 3 {
		t.Errorf("applied migration count = %d, want 3", count)
	}
}

func TestGetDefinitionWithoutArticle(t *testing.T) {
	_, store := newTestStore(t)
	ctx := context.Background()

	definition := dictionary.Definition{
		Word:         "unerträglich",
		Meaning:      "schwer zu ertragen",
		PartOfSpeech: "Adjektiv",
		Article:      "",
	}

	err := store.SaveDefinition(ctx, "unerträglich", definition)
	if err != nil {
		t.Fatal(err)
	}

	retrieved, err := store.GetDefinition(ctx, "unerträglich")
	if err != nil {
		t.Fatal(err)
	}

	if retrieved.Article != "" {
		t.Errorf("expected empty article, got %q", retrieved.Article)
	}
}

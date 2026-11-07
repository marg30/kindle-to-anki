package importer

import (
	"context"
	"database/sql"
	"os"
	"testing"

	_ "modernc.org/sqlite"
)

// Scenario: Successfully import vocabulary from a real Kindle database.
func TestImportRealKindleDatabase(t *testing.T) {
	// Given: I have a valid Kindle vocabulary database.
	dbPath := os.Getenv("KINDLE_DB_PATH")
	if dbPath == "" {
		t.Fatal("KINDLE_DB_PATH environment variable is required")
	}

	db, err := sql.Open("sqlite", "file:"+dbPath+"?mode=ro")
	if err != nil {
		t.Fatalf("open Kindle database: %v", err)
	}
	defer db.Close()

	// When: I import the vocabulary.
	occurrences, err := Import(context.Background(), db)

	// Then: The import should complete without errors.
	if err != nil {
		t.Fatalf("import Kindle database: %v", err)
	}

	// Then: The database should contain imported occurrences.
	if len(occurrences) == 0 {
		t.Fatal("expected at least one vocabulary occurrence")
	}

	// Then: Every occurrence should have a word and a book.
	for _, occurrence := range occurrences {
		if occurrence.Vocabulary.ID == "" {
			t.Error("found occurrence without a vocabulary ID")
		}

		if occurrence.Vocabulary.Word == "" {
			t.Error("found occurrence without a word")
		}

		if occurrence.Book.ID == "" {
			t.Error("found occurrence without a book ID")
		}
	}

	t.Logf("Successfully imported %d vocabulary occurrences", len(occurrences))
}

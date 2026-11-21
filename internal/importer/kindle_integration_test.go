package importer

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

// This integration test uses the anonymized Kindle database bundled in testdata.
func TestImportBundledKindleDatabase(t *testing.T) {
	dbPath := filepath.Join("testdata", "vocab.db")
	db, err := sql.Open("sqlite", "file:"+dbPath+"?mode=ro")
	if err != nil {
		t.Fatalf("open Kindle database: %v", err)
	}
	defer db.Close()

	occurrences, err := Import(context.Background(), db)
	if err != nil {
		t.Fatalf("import Kindle database: %v", err)
	}
	if len(occurrences) != 1897 {
		t.Fatalf("Import() returned %d occurrences, want 1897", len(occurrences))
	}

	books, err := ListBooks(context.Background(), db)
	if err != nil {
		t.Fatalf("ListBooks() error = %v", err)
	}
	if len(books) != 14 {
		t.Fatalf("ListBooks() returned %d books, want 14", len(books))
	}

	for i, occurrence := range occurrences {
		if occurrence.Vocabulary.ID == "" || occurrence.Vocabulary.Word == "" {
			t.Errorf("occurrence %d has missing vocabulary ID or word", i)
		}
		if occurrence.Book.ID == "" || occurrence.Book.Title == "" {
			t.Errorf("occurrence %d has missing book ID or title", i)
		}
	}
	t.Logf("Imported %d occurrences from %d books", len(occurrences), len(books))
}

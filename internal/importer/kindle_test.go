package importer

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func createTestDB(t *testing.T) *sql.DB {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "test.db")

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}

	// Keep the test database on one connection.
	db.SetMaxOpenConns(1)

	schema, err := os.ReadFile("testdata/schema.sql")
	if err != nil {
		t.Fatalf("read schema: %v", err)
	}

	if _, err := db.Exec(string(schema)); err != nil {
		t.Fatalf("create schema: %v", err)
	}

	t.Cleanup(func() {
		db.Close()
	})

	return db
}

func TestImportOneOccurrence(t *testing.T) {
	db := createTestDB(t)

	_, err := db.Exec(`
        INSERT INTO WORDS (id, word, stem, lang, category)
        VALUES ('word-1', 'Häuser', 'Haus', 'de', 'noun');

        INSERT INTO BOOK_INFO (id, title, authors, lang)
        VALUES ('book-10', 'German Stories', 'Example Author', 'de');

        INSERT INTO LOOKUPS (id, word_key, book_key, usage)
        VALUES ('lookup-100', 'word-1', 'book-10', 'Die Häuser stehen am Fluss.');
    `)
	if err != nil {
		t.Fatalf("insert test data: %v", err)
	}

	got, err := Import(context.Background(), db)
	if err != nil {
		t.Fatalf("Import() error = %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("Import() returned %d occurrences, want 1", len(got))
	}

	occurrence := got[0]

	if occurrence.Vocabulary.ID != "word-1" {
		t.Errorf("Vocabulary.ID = %q, want word-1", occurrence.Vocabulary.ID)
	}

	if occurrence.Vocabulary.Word != "Häuser" {
		t.Errorf("Vocabulary.Word = %q, want %q",
			occurrence.Vocabulary.Word, "Häuser")
	}

	if occurrence.Vocabulary.Stem != "Haus" {
		t.Errorf("Vocabulary.Stem = %q, want %q",
			occurrence.Vocabulary.Stem, "Haus")
	}

	if occurrence.Book.ID != "book-10" {
		t.Errorf("Book.ID = %q, want book-10", occurrence.Book.ID)
	}

	if occurrence.Book.Title != "German Stories" {
		t.Errorf("Book.Title = %q, want %q",
			occurrence.Book.Title, "German Stories")
	}

	if occurrence.Context != "Die Häuser stehen am Fluss." {
		t.Errorf("Context = %q, want %q",
			occurrence.Context, "Die Häuser stehen am Fluss.")
	}
}

func TestImportRepeatedOccurrences(t *testing.T) {
	db := createTestDB(t)

	_, err := db.Exec(`
		INSERT INTO WORDS (id, word, stem, lang, category)
        VALUES ('word-1', 'Häuser', 'Haus', 'de', 'noun');

        INSERT INTO BOOK_INFO (id, title, authors, lang)
        VALUES ('book-10', 'German Stories', 'Example Author', 'de');

		INSERT INTO LOOKUPS (id, word_key, book_key, usage)
		VALUES
			('lookup-100', 'word-1', 'book-10', 'Die Häuser stehen am Fluss.'),
			('lookup-101', 'word-1', 'book-10', 'Die alten Häuser sind schön.');
	`)
	if err != nil {
		t.Fatalf("insert test data: %v", err)
	}

	got, err := Import(context.Background(), db)
	if err != nil {
		t.Fatalf("Import() error = %v", err)
	}

	if len(got) != 2 {
		t.Fatalf("Import() returned %d occurrences, want 2", len(got))
	}

	occurrence1 := got[0]
	occurrence2 := got[1]

	if occurrence1.Vocabulary.ID != "word-1" {
		t.Errorf("Vocabulary.ID = %q, want word-1", occurrence1.Vocabulary.ID)
	}

	if occurrence2.Vocabulary.ID != "word-1" {
		t.Errorf("Vocabulary.ID = %q, want word-1", occurrence2.Vocabulary.ID)
	}

	if occurrence1.Context == occurrence2.Context {
		t.Errorf("Expected different contexts for repeated occurrences, got %q and %q",
			occurrence1.Context, occurrence2.Context)
	}
}

func TestDuplicateWords(t *testing.T) {
	db := createTestDB(t)

	_, err := db.Exec(`
		INSERT INTO WORDS (id, word, stem, lang, category)
		VALUES ('word-1', 'Häuser', 'Haus', 'de', 'noun'),
			   ('word-2', 'Häuser', 'Haus', 'de', 'noun');

		INSERT INTO BOOK_INFO (id, title, authors, lang)
		VALUES ('book-10', 'German Stories', 'Example Author', 'de');
		INSERT INTO LOOKUPS (id, word_key, book_key, usage)
		VALUES ('lookup-100', 'word-1', 'book-10', 'Die Häuser stehen am Fluss.'),
			   ('lookup-101', 'word-2', 'book-10', 'Die alten Häuser sind schön.');
	`)
	if err != nil {
		t.Fatalf("insert test data: %v", err)
	}

	got, err := Import(context.Background(), db)
	if err != nil {
		t.Fatalf("Import() error = %v", err)
	}

	if len(got) != 2 {
		t.Fatalf("Import() returned %d occurrences, want 2", len(got))
	}

	occurrence1 := got[0]
	occurrence2 := got[1]

	if occurrence1.Vocabulary.ID != "word-1" {
		t.Errorf("Vocabulary.ID = %q, want word-1", occurrence1.Vocabulary.ID)
	}

	if occurrence2.Vocabulary.ID != "word-2" {
		t.Errorf("Vocabulary.ID = %q, want word-2", occurrence2.Vocabulary.ID)
	}
}

func TestMultipleBooks(t *testing.T) {
	db := createTestDB(t)

	_, err := db.Exec(`
		INSERT INTO WORDS (id, word, stem, lang, category)
		VALUES ('word-1', 'Häuser', 'Haus', 'de', 'noun');
		INSERT INTO BOOK_INFO (id, title, authors, lang)
		VALUES ('book-10', 'German Stories', 'Example Author', 'de'),
			   ('book-20', 'More German Stories', 'Another Author', 'de');
		INSERT INTO LOOKUPS (id, word_key, book_key, usage)
		VALUES ('lookup-100', 'word-1', 'book-10', 'Die Häuser stehen am Fluss.'),
			   ('lookup-101', 'word-1', 'book-20', 'Die alten Häuser sind schön.');
	`)
	if err != nil {
		t.Fatalf("insert test data: %v", err)
	}

	got, err := Import(context.Background(), db)
	if err != nil {
		t.Fatalf("Import() error = %v", err)
	}

	if len(got) != 2 {
		t.Fatalf("Import() returned %d occurrences, want 2", len(got))
	}

	occurrence1 := got[0]
	occurrence2 := got[1]

	if occurrence1.Vocabulary.ID != "word-1" {
		t.Errorf("Vocabulary.ID = %q, want word-1", occurrence1.Vocabulary.ID)
	}

	if occurrence2.Vocabulary.ID != "word-1" {
		t.Errorf("Vocabulary.ID = %q, want word-1", occurrence2.Vocabulary.ID)
	}

	if occurrence1.Book.ID == occurrence2.Book.ID {
		t.Errorf("Expected different books for occurrences, got Book.ID = %q for both", occurrence1.Book.ID)
	}

	if occurrence1.Book.ID != "book-10" && occurrence1.Book.ID != "book-20" {
		t.Errorf("Unexpected Book.ID = %q for occurrence1, want book-10 or book-20", occurrence1.Book.ID)
	}

	if occurrence2.Book.ID != "book-10" && occurrence2.Book.ID != "book-20" {
		t.Errorf("Unexpected Book.ID = %q for occurrence2, want book-10 or book-20", occurrence2.Book.ID)
	}
}

func TestImportEmptyDatabase(t *testing.T) {
	db := createTestDB(t)

	got, err := Import(context.Background(), db)
	if err != nil {
		t.Fatalf("Import() error = %v", err)
	}

	if len(got) != 0 {
		t.Fatalf("Import() returned %d occurrences, want 0", len(got))
	}

}

func TestListBooks(t *testing.T) {
	db := createTestDB(t)
	_, err := db.Exec(`
		INSERT INTO WORDS (id, word, stem, lang, category)
		VALUES ('word-1', 'Häuser', 'Haus', 'de', 'noun');
		INSERT INTO BOOK_INFO (id, title, authors, lang)
		VALUES ('book-10', 'German Stories', 'Example Author', 'de'),
			   ('book-20', 'More German Stories', 'Another Author', 'de');
		INSERT INTO LOOKUPS (id, word_key, book_key, usage)
		VALUES ('lookup-100', 'word-1', 'book-10', 'Die Häuser stehen am Fluss.'),
			   ('lookup-101', 'word-1', 'book-20', 'Die alten Häuser sind schön.');
	`)
	if err != nil {
		t.Fatalf("insert test data: %v", err)
	}

	got, err := ListBooks(context.Background(), db)
	if err != nil {
		t.Fatalf("ListBooks() error = %v", err)
	}

	if len(got) != 2 {
		t.Fatalf("ListBooks() returned %d books, want 2", len(got))
	}
}

func TestImportBook(t *testing.T) {
	db := createTestDB(t)
	_, err := db.Exec(`
		INSERT INTO BOOK_INFO (id, title, authors, lang)
		VALUES ('book-10', 'German Stories', 'Example Author', 'de');
	`)
	if err != nil {
		t.Fatalf("insert test data: %v", err)
	}

	got, err := ImportBook(context.Background(), db, "book-10")
	if err != nil {
		t.Fatalf("ImportBook() error = %v", err)
	}

	if len(got) != 0 {
		t.Fatalf("ImportBook() returned %d occurrences, want 0", len(got))
	}
}

func TestImportBookNotFound(t *testing.T) {
	db := createTestDB(t)
	got, err := ImportBook(context.Background(), db, "non-existent-book")
	if err != nil {
		t.Fatalf("ImportBook() error = %v", err)
	}

	if len(got) != 0 {
		t.Fatalf("ImportBook() returned %d occurrences, want 0", len(got))
	}
}

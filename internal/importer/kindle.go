package importer

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

type Book struct {
	ID       string
	ASIN     string
	Title    string
	Authors  string
	Language string
}

type VocabularyEntry struct {
	ID       string
	Word     string
	Stem     string
	Language string
	Category string
}

type WordOccurrence struct {
	Vocabulary VocabularyEntry
	Book       Book
	Context    string
}

type BookSummary struct {
	ID              string
	ASIN            string
	Title           string
	Authors         string
	Language        string
	VocabularyCount int
	OccurrenceCount int
}

func Import(ctx context.Context, db *sql.DB) ([]WordOccurrence, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT
			w.id, COALESCE(w.word,''), COALESCE(w.stem,''), COALESCE(w.lang,''), COALESCE(w.category,''),
			b.id, COALESCE(b.asin,''), COALESCE(b.title,''), COALESCE(b.authors,''), COALESCE(b.lang,''),
			COALESCE(l.usage,'')
		FROM LOOKUPS l
		JOIN WORDS w ON l.word_key = w.id
		JOIN BOOK_INFO b ON l.book_key = b.id
	`)
	if err != nil {
		return nil, fmt.Errorf("query Kindle vocabulary: %w", err)
	}
	defer rows.Close()

	var occurrences []WordOccurrence
	for rows.Next() {
		var occ WordOccurrence
		if err := rows.Scan(
			&occ.Vocabulary.ID, &occ.Vocabulary.Word, &occ.Vocabulary.Stem, &occ.Vocabulary.Language, &occ.Vocabulary.Category,
			&occ.Book.ID, &occ.Book.ASIN, &occ.Book.Title, &occ.Book.Authors, &occ.Book.Language,
			&occ.Context,
		); err != nil {
			return nil, err
		}
		occurrences = append(occurrences, occ)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return occurrences, nil
}

func ListBooks(ctx context.Context, db *sql.DB) ([]BookSummary, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT
			b.id,
			COALESCE(b.asin, ''),
			b.title,
			b.authors,
			b.lang,
			COUNT(DISTINCT l.word_key) AS vocabulary_count,
			COUNT(l.id) AS occurrence_count
		FROM BOOK_INFO b
		JOIN LOOKUPS l ON l.book_key = b.id
		GROUP BY b.id
		ORDER BY b.title;
	`)
	if err != nil {
		return nil, fmt.Errorf("query Kindle books: %w", err)
	}
	defer rows.Close()

	var booksSummaries []BookSummary
	for rows.Next() {
		var bookSummary BookSummary
		if err := rows.Scan(
			&bookSummary.ID, &bookSummary.ASIN, &bookSummary.Title, &bookSummary.Authors, &bookSummary.Language,
			&bookSummary.VocabularyCount, &bookSummary.OccurrenceCount,
		); err != nil {
			return nil, err
		}
		booksSummaries = append(booksSummaries, bookSummary)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return booksSummaries, nil
}

func ImportBook(ctx context.Context, db *sql.DB, bookID string) ([]WordOccurrence, error) {

	query := `
		SELECT
			w.id, COALESCE(w.word,''), COALESCE(w.stem,''), COALESCE(w.lang,''), COALESCE(w.category,''),
			b.id, COALESCE(b.asin,''), COALESCE(b.title,''), COALESCE(b.authors,''), COALESCE(b.lang,''),
			COALESCE(l.usage,'')
		FROM LOOKUPS l
		JOIN WORDS w ON l.word_key = w.id
		JOIN BOOK_INFO b ON l.book_key = b.id
		WHERE b.id = ?
	`
	rows, err := db.QueryContext(ctx, query, bookID)

	if err != nil {
		return nil, fmt.Errorf("query Kindle vocabulary for book %s: %w", bookID, err)
	}
	defer rows.Close()

	var occurrences []WordOccurrence
	for rows.Next() {
		var occ WordOccurrence
		if err := rows.Scan(
			&occ.Vocabulary.ID, &occ.Vocabulary.Word, &occ.Vocabulary.Stem, &occ.Vocabulary.Language, &occ.Vocabulary.Category,
			&occ.Book.ID, &occ.Book.ASIN, &occ.Book.Title, &occ.Book.Authors, &occ.Book.Language,
			&occ.Context,
		); err != nil {
			return nil, err
		}
		occurrences = append(occurrences, occ)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return occurrences, nil
}

func ImportBooks(
	ctx context.Context,
	db *sql.DB,
	bookIDs []string,
) ([]WordOccurrence, error) {
	if len(bookIDs) == 0 {
		return nil, fmt.Errorf("no book IDs provided")
	}

	placeholders := make([]string, len(bookIDs))
	args := make([]any, len(bookIDs))

	for i, id := range bookIDs {
		placeholders[i] = "?"
		args[i] = id
	}

	query := `
        SELECT
            w.id,
            COALESCE(w.word, ''),
            COALESCE(w.stem, ''),
            COALESCE(w.lang, ''),
            COALESCE(w.category, ''),
            b.id,
            COALESCE(b.asin, ''),
            COALESCE(b.title, ''),
            COALESCE(b.authors, ''),
            COALESCE(b.lang, ''),
            COALESCE(l.usage, '')
        FROM LOOKUPS l
        JOIN WORDS w ON l.word_key = w.id
        JOIN BOOK_INFO b ON l.book_key = b.id
        WHERE b.id IN (` + strings.Join(placeholders, ",") + `)
    `

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("querying vocabulary occurrences: %w", err)
	}
	defer rows.Close()

	var occurrences []WordOccurrence

	for rows.Next() {
		var occurrence WordOccurrence

		err := rows.Scan(
			&occurrence.Vocabulary.ID,
			&occurrence.Vocabulary.Word,
			&occurrence.Vocabulary.Stem,
			&occurrence.Vocabulary.Language,
			&occurrence.Vocabulary.Category,
			&occurrence.Book.ID,
			&occurrence.Book.ASIN,
			&occurrence.Book.Title,
			&occurrence.Book.Authors,
			&occurrence.Book.Language,
			&occurrence.Context,
		)
		if err != nil {
			return nil, fmt.Errorf("scanning vocabulary occurrence: %w", err)
		}

		occurrences = append(occurrences, occurrence)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating vocabulary occurrences: %w", err)
	}

	return occurrences, nil
}

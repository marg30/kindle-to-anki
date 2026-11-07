package importer

import (
	"context"
	"database/sql"
	"fmt"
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

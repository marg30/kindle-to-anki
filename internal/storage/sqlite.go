package storage

import (
	"context"
	"database/sql"

	"github.com/marg30/kindle-to-anki/internal/dictionary"
)

type SQLiteStore struct {
	db *sql.DB
}

func NewSQLiteStore(db *sql.DB) *SQLiteStore {
	return &SQLiteStore{db: db}
}

func (s *SQLiteStore) SaveDefinition(
	ctx context.Context,
	word string,
	definition dictionary.Definition,
) error {
	query := `
        INSERT INTO definitions (word, meaning, part_of_speech)
        VALUES (?, ?, ?)
        ON CONFLICT(word) DO UPDATE SET
            meaning = excluded.meaning,
            part_of_speech = excluded.part_of_speech,
            updated_at = CURRENT_TIMESTAMP
    `

	_, err := s.db.ExecContext(
		ctx,
		query,
		word,
		definition.Meaning,
		definition.PartOfSpeech,
	)

	return err
}

func (s *SQLiteStore) GetDefinition(
	ctx context.Context,
	word string,
) (*dictionary.Definition, error) {
	query := `
		SELECT word, meaning, part_of_speech
		FROM definitions
		WHERE word = ?
	`
	row := s.db.QueryRowContext(ctx, query, word)
	var definition dictionary.Definition
	err := row.Scan(&definition.Word, &definition.Meaning, &definition.PartOfSpeech)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &definition, nil
}

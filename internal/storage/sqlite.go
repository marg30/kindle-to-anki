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
        INSERT INTO definitions (word, meaning, part_of_speech, article)
        VALUES (?, ?, ?, ?)
        ON CONFLICT(word) DO UPDATE SET
            meaning = excluded.meaning,
            part_of_speech = excluded.part_of_speech,
            article = excluded.article,
            updated_at = CURRENT_TIMESTAMP
    `

	_, err := s.db.ExecContext(
		ctx,
		query,
		word,
		definition.Meaning,
		definition.PartOfSpeech,
		definition.Article,
	)

	return err
}

func (s *SQLiteStore) GetDefinition(
	ctx context.Context,
	word string,
) (*dictionary.Definition, error) {
	query := `
		SELECT word, meaning, part_of_speech, article
		FROM definitions
		WHERE word = ?
	`
	row := s.db.QueryRowContext(ctx, query, word)
	var definition dictionary.Definition
	var article sql.NullString
	err := row.Scan(&definition.Word, &definition.Meaning, &definition.PartOfSpeech, &article)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if article.Valid {
		definition.Article = article.String
	}
	return &definition, nil
}

func (s *SQLiteStore) GetTranslation(
	ctx context.Context,
	text, sourceLang, targetLang string,
) (string, error) {
	query := `
		SELECT translation
		FROM translations
		WHERE text = ? AND source_lang = ? AND target_lang = ?
	`
	row := s.db.QueryRowContext(ctx, query, text, sourceLang, targetLang)
	var translation string
	err := row.Scan(&translation)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", ErrNotFound
		}
		return "", err
	}
	return translation, nil
}

func (s *SQLiteStore) SaveTranslation(
	ctx context.Context,
	text, sourceLang, targetLang, translation string,
) error {
	query := `
		INSERT INTO translations (text, source_lang, target_lang, translation)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(text, source_lang, target_lang) DO UPDATE SET
			translation = excluded.translation,
			updated_at = CURRENT_TIMESTAMP
	`
	_, err := s.db.ExecContext(
		ctx,
		query,
		text,
		sourceLang,
		targetLang,
		translation,
	)
	return err
}

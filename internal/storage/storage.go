package storage

import (
	"context"
	"errors"

	"github.com/marg30/kindle-to-anki/internal/dictionary"
)

var ErrNotFound = errors.New("record not found")

type VocabularyStore interface {
	SaveDefinition(ctx context.Context, word string, definition dictionary.Definition) error
	GetDefinition(ctx context.Context, word string) (*dictionary.Definition, error)
	GetTranslation(ctx context.Context, text, sourceLang, targetLang string) (string, error)
	SaveTranslation(ctx context.Context, text, sourceLang, targetLang, translation string) error
}

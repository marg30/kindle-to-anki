package app

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/marg30/kindle-to-anki/internal/dictionary"
	"github.com/marg30/kindle-to-anki/internal/exporter"
	"github.com/marg30/kindle-to-anki/internal/importer"
	"github.com/marg30/kindle-to-anki/internal/storage"
	"github.com/marg30/kindle-to-anki/internal/translator"
)

type Processor struct {
	store      storage.VocabularyStore
	dictionary dictionary.Dictionary
	translator translator.Translator
}

func NewProcessor(
	store storage.VocabularyStore,
	dict dictionary.Dictionary,
	trans translator.Translator,
) *Processor {
	return &Processor{
		store:      store,
		dictionary: dict,
		translator: trans,
	}
}

func (p *Processor) Process(
	ctx context.Context,
	entry importer.WordOccurrence,
) (exporter.AnkiNote, error) {
	definition, err := p.processVocabulary(ctx, entry.Vocabulary.Word)
	if err != nil || definition == nil {
		log.Printf("processing vocabulary for word '%s': %v", entry.Vocabulary.Word, err)
		translated_word, _ := p.getOrTranslate(ctx, entry.Vocabulary.Word, "de", "en")
		translated_context, _ := p.getOrTranslate(ctx, entry.Context, "de", "en")
		ankiNote := buildAnkiNote(entry, definition, "", translated_context, translated_word)
		return ankiNote, nil
	}
	translated_definition, err := p.getOrTranslate(ctx, definition.Meaning, "de", "en")
	translated_context, err := p.getOrTranslate(ctx, entry.Context, "de", "en")
	translated_word, err := p.getOrTranslate(ctx, entry.Vocabulary.Word, "de", "en")

	ankiNote := buildAnkiNote(entry, definition, translated_definition, translated_context, translated_word)
	return ankiNote, nil
}

func buildAnkiNote(
	entry importer.WordOccurrence,
	definition *dictionary.Definition,
	translatedDefinition string,
	translatedContext string,
	translatedWord string,
) exporter.AnkiNote {
	word := entry.Vocabulary.Word

	if definition != nil {
		word = definition.Word
	}

	if definition != nil && definition.Article != "" {
		word = definition.Article + " " + word
	}

	return exporter.AnkiNote{
		Word:                  word,
		Definition:            definitionMeaning(definition),
		PartOfSpeech:          definitionPartOfSpeech(definition),
		Sentence:              entry.Context,
		Translation:           translatedWord,
		SentenceTranslation:   translatedContext,
		DefinitionTranslation: translatedDefinition,
		Book:                  entry.Book.Title,
	}
}

func (p *Processor) processVocabulary(
	ctx context.Context,
	word string,
) (*dictionary.Definition, error) {
	// Retrieve or save definitions.

	storedDefinition, err := p.store.GetDefinition(ctx, word)
	if err != nil && !errors.Is(err, storage.ErrNotFound) {
		return nil, fmt.Errorf("retrieve cached definition for %q: %w", word, err)
	}

	if storedDefinition != nil {
		log.Printf("Definition for %q found in local store.", word)
		return storedDefinition, nil
	}
	definition, err := p.dictionary.Lookup(ctx, word)

	if err != nil {
		if errors.Is(err, dictionary.ErrNotFound) {
			log.Printf("%s: No definition found.\n", word)
			return nil, nil
		}

		log.Printf("Could not look up %q: %v", word, err)
		return nil, err
	}
	if err := p.store.SaveDefinition(ctx, word, *definition); err != nil {
		return nil, fmt.Errorf("save definition for %q: %w", word, err)
	}

	return definition, nil
}

func (p *Processor) getOrTranslate(
	ctx context.Context,
	text string,
	sourceLang string,
	targetLang string,
) (string, error) {
	translation, err := p.store.GetTranslation(
		ctx, text, sourceLang, targetLang,
	)

	if err == nil {
		return translation, nil
	}

	if !errors.Is(err, storage.ErrNotFound) {
		return "", err
	}

	translation, err = p.translator.Translate(
		ctx, text, sourceLang, targetLang,
	)
	if err != nil {
		return "", err
	}

	if err := p.store.SaveTranslation(
		ctx, text, sourceLang, targetLang, translation,
	); err != nil {
		return "", err
	}

	return translation, nil
}

func definitionMeaning(definition *dictionary.Definition) string {
	if definition == nil {
		return ""
	}
	return definition.Meaning
}

func definitionPartOfSpeech(definition *dictionary.Definition) string {
	if definition == nil {
		return ""
	}
	return definition.PartOfSpeech
}

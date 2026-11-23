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
	store          storage.VocabularyStore
	dictionary     dictionary.Dictionary
	translator     translator.Translator
	targetLanguage string
}

func NewProcessor(
	store storage.VocabularyStore,
	dict dictionary.Dictionary,
	trans translator.Translator,
	targetLanguage string,
) *Processor {
	return &Processor{
		store:          store,
		dictionary:     dict,
		translator:     trans,
		targetLanguage: targetLanguage,
	}
}

func (p *Processor) Process(
	ctx context.Context,
	entry importer.WordOccurrence,
) (exporter.AnkiNote, ProcessStats, error) {
	var stats ProcessStats

	// 1. Retrieve the definition.
	definition, definitionStats, err := p.processVocabulary(
		ctx,
		entry.Vocabulary,
	)
	stats = definitionStats

	if err != nil {
		return exporter.AnkiNote{}, stats, fmt.Errorf(
			"process vocabulary %q: %w",
			entry.Vocabulary.Word,
			err,
		)
	}

	// 2. Translate the word.
	translatedWord, cached, err := p.getOrTranslate(
		ctx, entry.Vocabulary.Word, "de", p.targetLanguage,
	)
	recordTranslationStats(&stats, cached, err)
	if err != nil {
		return exporter.AnkiNote{}, stats, fmt.Errorf(
			"translate word %q: %w",
			entry.Vocabulary.Word,
			err,
		)
	}

	// 3. Translate the definition if available.
	translatedDefinition := ""

	if definition != nil && definition.Meaning != "" {
		translatedDefinition, cached, err = p.getOrTranslate(
			ctx, definition.Meaning, "de", p.targetLanguage,
		)
		recordTranslationStats(&stats, cached, err)

		if err != nil {
			return exporter.AnkiNote{}, stats, fmt.Errorf(
				"translate definition for %q: %w",
				entry.Vocabulary.Word,
				err,
			)
		}
	}

	// 4. Translate the Kindle context.
	translatedContext := ""

	if entry.Context != "" {
		translatedContext, cached, err = p.getOrTranslate(
			ctx, entry.Context, "de", p.targetLanguage,
		)
		recordTranslationStats(&stats, cached, err)

		if err != nil {
			return exporter.AnkiNote{}, stats, fmt.Errorf(
				"translate context for %q: %w",
				entry.Vocabulary.Word,
				err,
			)
		}
	}

	// 5. Build the Anki note.
	note := buildAnkiNote(
		entry,
		definition,
		translatedDefinition,
		translatedContext,
		translatedWord,
	)

	return note, stats, nil
}

func recordTranslationStats(
	stats *ProcessStats,
	cached bool,
	err error,
) {
	if cached {
		stats.TranslationCacheHits++
	} else if err == nil {
		stats.TranslationAPIRequests++
	}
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
	vocab importer.VocabularyEntry,
) (*dictionary.Definition, ProcessStats, error) {
	var stats ProcessStats

	// Check local cache.
	storedDefinition, err := p.store.GetDefinition(ctx, vocab.Word)

	if err != nil && !errors.Is(err, storage.ErrNotFound) {
		return nil, stats, fmt.Errorf(
			"retrieve cached definition for %q: %w",
			vocab.Word,
			err,
		)
	}

	if err == nil {
		stats.DefinitionCacheHit = true
		stats.ResolvedLemma = vocab.Word
		log.Printf("Definition for %q found in local store.", vocab.Word)

		return storedDefinition, stats, nil
	}

	// Check lemma in local cache
	storedDefinition, err = p.store.GetDefinition(ctx, vocab.Stem)

	if err != nil && !errors.Is(err, storage.ErrNotFound) {
		return nil, stats, fmt.Errorf(
			"retrieve cached definition for %q: %w",
			vocab.Stem,
			err,
		)
	}

	if err == nil {
		stats.DefinitionCacheHit = true
		stats.ResolvedLemma = vocab.Stem
		log.Printf("Definition for %q found in local store.", vocab.Stem)

		return storedDefinition, stats, nil
	}

	// Query DWDS.
	stats.DefinitionAPIRequest = true

	definition, err := p.dictionary.Lookup(ctx, vocab.Word)

	if err != nil {
		if errors.Is(err, dictionary.ErrNotFound) {
			stats.DictionaryMiss = true
			log.Printf("%s: No definition found.", vocab.Word)

			// Search with lemma
			definition, err = p.dictionary.Lookup(ctx, vocab.Stem)
			if err != nil {
				if errors.Is(err, dictionary.ErrNotFound) {
					stats.DictionaryMiss = true
					log.Printf("%s: No definition found.", vocab.Word)

					return nil, stats, nil
				}

				return nil, stats, fmt.Errorf(
					"look up definition for %q: %w",
					vocab.Stem,
					err,
				)
			}

			stats.DictionaryMethod = "DWDS"
			stats.ResolvedLemma = vocab.Stem

			// Save definition.
			if err := p.store.SaveDefinition(ctx, vocab.Word, *definition); err != nil {
				return nil, stats, fmt.Errorf(
					"save definition for %q: %w",
					vocab.Word,
					err,
				)
			}

			return definition, stats, nil
		}

		return nil, stats, fmt.Errorf(
			"look up definition for %q: %w",
			vocab.Word,
			err,
		)
	}

	stats.DictionaryMethod = "DWDS"
	stats.ResolvedLemma = vocab.Word

	// Save definition.
	if err := p.store.SaveDefinition(ctx, vocab.Word, *definition); err != nil {
		return nil, stats, fmt.Errorf(
			"save definition for %q: %w",
			vocab.Word,
			err,
		)
	}

	return definition, stats, nil
}

func (p *Processor) getOrTranslate(
	ctx context.Context,
	text string,
	sourceLang string,
	targetLang string,
) (string, bool, error) {
	translation, err := p.store.GetTranslation(
		ctx, text, sourceLang, targetLang,
	)

	if err == nil {
		return translation, true, nil
	}

	if !errors.Is(err, storage.ErrNotFound) {
		return "", false, fmt.Errorf(
			"retrieve cached translation: %w",
			err,
		)
	}

	translation, err = p.translator.Translate(
		ctx, text, sourceLang, targetLang,
	)

	if err != nil {
		return "", false, fmt.Errorf(
			"translate text: %w",
			err,
		)
	}

	if err := p.store.SaveTranslation(
		ctx, text, sourceLang, targetLang, translation,
	); err != nil {
		return "", false, fmt.Errorf(
			"save translation: %w",
			err,
		)
	}

	return translation, false, nil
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

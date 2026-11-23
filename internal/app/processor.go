package app

import (
	"context"
	"errors"
	"fmt"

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
	translatedDefinition, err := p.translateOptional(
		ctx,
		definitionMeaning(definition),
		&stats,
	)

	if err != nil {
		return exporter.AnkiNote{}, stats, fmt.Errorf(
			"translate definition for %q: %w",
			entry.Vocabulary.Word,
			err,
		)
	}

	// 4. Translate the Kindle context.
	translatedContext, err := p.translateOptional(
		ctx,
		entry.Context,
		&stats,
	)

	if err != nil {
		return exporter.AnkiNote{}, stats, fmt.Errorf(
			"translate context for %q: %w",
			entry.Vocabulary.Word,
			err,
		)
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

	// 1. Check cache using original word.
	definition, err := p.store.GetDefinition(ctx, vocab.Word)

	if err == nil {
		stats.DefinitionCacheHit = true
		stats.DictionaryFound = true
		stats.DictionaryMethod = "cache_word"
		stats.ResolvedLemma = vocab.Word

		return definition, stats, nil
	}

	if !errors.Is(err, storage.ErrNotFound) {
		return nil, stats, fmt.Errorf(
			"retrieve cached definition for %q: %w",
			vocab.Word,
			err,
		)
	}

	// 2. Check cache using Kindle stem.
	if vocab.Stem != "" && vocab.Stem != vocab.Word {
		definition, err = p.store.GetDefinition(ctx, vocab.Stem)

		if err == nil {
			stats.DefinitionCacheHit = true
			stats.DictionaryFound = true
			stats.DictionaryMethod = "cache_stem"
			stats.ResolvedLemma = vocab.Stem

			return definition, stats, nil
		}

		if !errors.Is(err, storage.ErrNotFound) {
			return nil, stats, fmt.Errorf(
				"retrieve cached definition for %q: %w",
				vocab.Stem,
				err,
			)
		}
	}

	// 3. Try DWDS with the original word.
	stats.DefinitionAPIRequests++
	definition, err = p.dictionary.Lookup(ctx, vocab.Word)

	if err == nil {
		return p.saveDefinition(
			ctx,
			vocab.Word,
			definition,
			&stats,
			"original_word",
		)
	}

	if !errors.Is(err, dictionary.ErrNotFound) {
		return nil, stats, fmt.Errorf(
			"look up definition for %q: %w",
			vocab.Word,
			err,
		)
	}

	// 4. Try DWDS with Kindle's stem.
	if vocab.Stem != "" && vocab.Stem != vocab.Word {
		stats.DefinitionAPIRequests++
		definition, err = p.dictionary.Lookup(ctx, vocab.Stem)

		if err == nil {
			return p.saveDefinition(
				ctx,
				vocab.Word,
				definition,
				&stats,
				"kindle_stem",
			)
		}

		if !errors.Is(err, dictionary.ErrNotFound) {
			return nil, stats, fmt.Errorf(
				"look up definition for %q: %w",
				vocab.Stem,
				err,
			)
		}
	}

	// 5. Neither candidate was found.
	stats.DictionaryMiss = true
	stats.DictionaryFound = false

	return nil, stats, nil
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

func (p *Processor) saveDefinition(
	ctx context.Context,
	cacheKey string,
	definition *dictionary.Definition,
	stats *ProcessStats,
	method string,
) (*dictionary.Definition, ProcessStats, error) {
	stats.DictionaryFound = true
	stats.DictionaryMiss = false
	stats.DictionaryMethod = method
	stats.ResolvedLemma = definition.Word

	if err := p.store.SaveDefinition(
		ctx,
		cacheKey,
		*definition,
	); err != nil {
		return nil, *stats, fmt.Errorf(
			"save definition for %q: %w",
			cacheKey,
			err,
		)
	}

	return definition, *stats, nil
}

func (p *Processor) translateOptional(
	ctx context.Context,
	text string,
	stats *ProcessStats,
) (string, error) {
	if text == "" {
		return "", nil
	}

	translation, cached, err := p.getOrTranslate(
		ctx,
		text,
		"de",
		p.targetLanguage,
	)

	recordTranslationStats(stats, cached, err)

	return translation, err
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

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
	definition, stats, err := p.processVocabulary(ctx, entry.Vocabulary)
	if err != nil {
		return exporter.AnkiNote{}, stats, fmt.Errorf(
			"process vocabulary %q: %w",
			entry.Vocabulary.Word,
			err,
		)
	}

	translatedWord, translatedDefinition, translatedContext, err :=
		p.translateEntry(ctx, entry, definition, &stats)
	if err != nil {
		return exporter.AnkiNote{}, stats, err
	}

	note := buildAnkiNote(
		entry,
		definition,
		translatedDefinition,
		translatedContext,
		translatedWord,
	)

	return note, stats, nil
}

func (p *Processor) translateEntry(
	ctx context.Context,
	entry importer.WordOccurrence,
	definition *dictionary.Definition,
	stats *ProcessStats,
) (string, string, string, error) {
	word := entry.Vocabulary.Word

	translatedWord, cached, err := p.getOrTranslate(
		ctx, word, "de", p.targetLanguage,
	)
	recordTranslationStats(stats, cached, err)

	if err != nil {
		return "", "", "", fmt.Errorf(
			"translate word %q: %w",
			word,
			err,
		)
	}

	translatedDefinition, err := p.translateOptional(
		ctx,
		definitionMeaning(definition),
		stats,
	)
	if err != nil {
		return "", "", "", fmt.Errorf(
			"translate definition for %q: %w",
			word,
			err,
		)
	}

	translatedContext, err := p.translateOptional(
		ctx,
		entry.Context,
		stats,
	)
	if err != nil {
		return "", "", "", fmt.Errorf(
			"translate context for %q: %w",
			word,
			err,
		)
	}

	return translatedWord, translatedDefinition, translatedContext, nil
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

	// First, check the cache using the original word.
	definition, found, err := p.getCachedDefinition(
		ctx,
		vocab.Word,
		"cache_word",
		&stats,
	)
	if err != nil {
		return nil, stats, err
	}
	if found {
		return definition, stats, nil
	}

	// Then, check the cache using Kindle's stem.
	if vocab.Stem != "" && vocab.Stem != vocab.Word {
		definition, found, err = p.getCachedDefinition(
			ctx,
			vocab.Stem,
			"cache_stem",
			&stats,
		)
		if err != nil {
			return nil, stats, err
		}
		if found {
			return definition, stats, nil
		}
	}

	// If neither cache lookup succeeded, query the dictionary.
	definition, found, err = p.lookupAndCacheDefinition(
		ctx,
		vocab.Word,
		vocab.Word,
		"original_word",
		&stats,
	)
	if err != nil {
		return nil, stats, err
	}
	if found {
		return definition, stats, nil
	}

	// Finally, try Kindle's stem if it differs from the original word.
	if vocab.Stem != "" && vocab.Stem != vocab.Word {
		definition, found, err = p.lookupAndCacheDefinition(
			ctx,
			vocab.Stem,
			vocab.Word,
			"kindle_stem",
			&stats,
		)
		if err != nil {
			return nil, stats, err
		}
		if found {
			return definition, stats, nil
		}
	}

	stats.DictionaryMiss = true
	stats.DictionaryFound = false

	return nil, stats, nil
}

func (p *Processor) getCachedDefinition(
	ctx context.Context,
	word string,
	method string,
	stats *ProcessStats,
) (*dictionary.Definition, bool, error) {
	definition, err := p.store.GetDefinition(ctx, word)

	if errors.Is(err, storage.ErrNotFound) {
		return nil, false, nil
	}

	if err != nil {
		return nil, false, fmt.Errorf(
			"retrieve cached definition for %q: %w",
			word,
			err,
		)
	}

	stats.DefinitionCacheHit = true
	stats.DictionaryFound = true
	stats.DictionaryMethod = method

	stats.ResolvedLemma = word
	if definition != nil && definition.Word != "" {
		stats.ResolvedLemma = definition.Word
	}

	return definition, true, nil
}

func (p *Processor) lookupAndCacheDefinition(
	ctx context.Context,
	lookupWord string,
	cacheKey string,
	method string,
	stats *ProcessStats,
) (*dictionary.Definition, bool, error) {
	stats.DefinitionAPIRequests++

	definition, err := p.dictionary.Lookup(ctx, lookupWord)

	if errors.Is(err, dictionary.ErrNotFound) {
		return nil, false, nil
	}

	if err != nil {
		return nil, false, fmt.Errorf(
			"look up definition for %q: %w",
			lookupWord,
			err,
		)
	}

	if definition == nil {
		return nil, false, fmt.Errorf(
			"dictionary returned an empty definition for %q",
			lookupWord,
		)
	}

	if err := p.saveDefinition(
		ctx,
		cacheKey,
		definition,
		stats,
		method,
	); err != nil {
		return nil, false, err
	}

	return definition, true, nil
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
		return "", false, fmt.Errorf("translate text: %w", err)
	}

	if err := p.store.SaveTranslation(
		ctx, text, sourceLang, targetLang, translation,
	); err != nil {
		return "", false, fmt.Errorf("save translation: %w", err)
	}

	return translation, false, nil
}

func (p *Processor) saveDefinition(
	ctx context.Context,
	cacheKey string,
	definition *dictionary.Definition,
	stats *ProcessStats,
	method string,
) error {
	if err := p.store.SaveDefinition(
		ctx,
		cacheKey,
		*definition,
	); err != nil {
		return fmt.Errorf(
			"save definition for %q: %w",
			cacheKey,
			err,
		)
	}

	stats.DictionaryFound = true
	stats.DictionaryMiss = false
	stats.DictionaryMethod = method
	stats.ResolvedLemma = definition.Word

	return nil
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

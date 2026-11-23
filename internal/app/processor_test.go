package app

import (
	"context"
	"errors"
	"testing"

	"github.com/marg30/kindle-to-anki/internal/dictionary"
	"github.com/marg30/kindle-to-anki/internal/exporter"
	"github.com/marg30/kindle-to-anki/internal/importer"
	"github.com/marg30/kindle-to-anki/internal/storage"
)

type fakeStore struct {
	definition           *dictionary.Definition
	definitionErr        error
	translation          string
	translationErr       error
	savedDefinition      *dictionary.Definition
	savedTranslation     string
	getTranslationCalls  int
	saveTranslationCalls int
}

func (s *fakeStore) GetDefinition(context.Context, string) (*dictionary.Definition, error) {
	return s.definition, s.definitionErr
}
func (s *fakeStore) SaveDefinition(_ context.Context, _ string, d dictionary.Definition) error {
	s.savedDefinition = &d
	return nil
}
func (s *fakeStore) GetTranslation(context.Context, string, string, string) (string, error) {
	s.getTranslationCalls++
	return s.translation, s.translationErr
}
func (s *fakeStore) SaveTranslation(_ context.Context, _, _, _, translation string) error {
	s.saveTranslationCalls++
	s.savedTranslation = translation
	return nil
}

type fakeDictionary struct {
	definition *dictionary.Definition
	err        error
	calls      int
}

func (d *fakeDictionary) Lookup(context.Context, string) (*dictionary.Definition, error) {
	d.calls++
	return d.definition, d.err
}

type fakeTranslator struct {
	result                        string
	err                           error
	calls                         int
	gotText, gotSource, gotTarget string
}

func (tr *fakeTranslator) Translate(_ context.Context, text, source, target string) (string, error) {
	tr.calls++
	tr.gotText, tr.gotSource, tr.gotTarget = text, source, target
	return tr.result, tr.err
}

func TestProcessVocabularyUsesCachedDefinition(t *testing.T) {
	cached := &dictionary.Definition{Word: "Haus", Meaning: "Gebäude", Article: "das"}
	store := &fakeStore{definition: cached}
	dict := &fakeDictionary{}
	trans := &fakeTranslator{}
	processor := NewProcessor(store, dict, trans, "en")
	entry := importer.VocabularyEntry{Word: "Hauses", Stem: "Haus"}

	got, _, err := processor.processVocabulary(context.Background(), entry)
	if err != nil {
		t.Fatalf("processVocabulary() error = %v", err)
	}
	if got != cached {
		t.Fatal("processVocabulary() did not return cached definition")
	}
	if dict.calls != 0 {
		t.Errorf("dictionary called %d times, want 0", dict.calls)
	}
}

func TestProcessVocabularyLooksUpAndCachesDefinition(t *testing.T) {
	want := &dictionary.Definition{Word: "Haus", Meaning: "Gebäude", PartOfSpeech: "Substantiv", Article: "das"}
	store := &fakeStore{definitionErr: storage.ErrNotFound}
	dict := &fakeDictionary{definition: want}
	trans := &fakeTranslator{}
	processor := NewProcessor(store, dict, trans, "en")
	entry := importer.VocabularyEntry{Word: "Hauses", Stem: "Haus"}

	got, _, err := processor.processVocabulary(context.Background(), entry)
	if err != nil {
		t.Fatalf("processVocabulary() error = %v", err)
	}
	if got != want {
		t.Fatalf("definition = %#v, want %#v", got, want)
	}
	if dict.calls != 1 {
		t.Errorf("dictionary calls = %d, want 1", dict.calls)
	}
	if store.savedDefinition == nil || *store.savedDefinition != *want {
		t.Errorf("saved definition = %#v, want %#v", store.savedDefinition, want)
	}
}

func TestProcessVocabularyReturnsDictionaryNotFound(t *testing.T) {
	store := &fakeStore{definitionErr: storage.ErrNotFound}
	dict := &fakeDictionary{err: dictionary.ErrNotFound}
	trans := &fakeTranslator{}
	processor := NewProcessor(store, dict, trans, "en")
	entry := importer.VocabularyEntry{Word: "unbekanntes", Stem: "unbekannt"}

	got, _, err := processor.processVocabulary(context.Background(), entry)
	if err != nil {
		t.Fatalf("processVocabulary() error = %v, want nil for missing dictionary entry", err)
	}
	if got != nil {
		t.Errorf("definition = %#v, want nil", got)
	}
}

func TestProcessVocabularyPropagatesStorageError(t *testing.T) {
	storageErr := errors.New("database unavailable")
	store := &fakeStore{definitionErr: storageErr}
	dict := &fakeDictionary{}
	trans := &fakeTranslator{}
	processor := NewProcessor(store, dict, trans, "en")
	entry := importer.VocabularyEntry{Word: "Hauses", Stem: "Haus"}

	got, _, err := processor.processVocabulary(context.Background(), entry)
	if !errors.Is(err, storageErr) {
		t.Fatalf("error = %v, want wrapped storage error", err)
	}
	if got != nil {
		t.Errorf("definition = %#v, want nil", got)
	}
}

func TestGetOrTranslateUsesCache(t *testing.T) {
	store := &fakeStore{translation: "casa"}
	tr := &fakeTranslator{}
	dict := &fakeDictionary{}
	processor := NewProcessor(store, dict, tr, "en")
	got, _, err := processor.getOrTranslate(context.Background(), "Haus", "de", "es")
	if err != nil {
		t.Fatalf("getOrTranslate() error = %v", err)
	}
	if got != "casa" {
		t.Errorf("translation = %q, want casa", got)
	}
	if tr.calls != 0 {
		t.Errorf("translator calls = %d, want 0", tr.calls)
	}
}

func TestGetOrTranslateCallsTranslatorAndCaches(t *testing.T) {
	store := &fakeStore{translationErr: storage.ErrNotFound}
	tr := &fakeTranslator{result: "casa"}
	dict := &fakeDictionary{}
	processor := NewProcessor(store, dict, tr, "en")
	got, _, err := processor.getOrTranslate(context.Background(), "Haus", "de", "es")
	if err != nil {
		t.Fatalf("getOrTranslate() error = %v", err)
	}
	if got != "casa" {
		t.Errorf("translation = %q, want casa", got)
	}
	if tr.calls != 1 {
		t.Errorf("translator calls = %d, want 1", tr.calls)
	}
	if tr.gotText != "Haus" || tr.gotSource != "de" || tr.gotTarget != "es" {
		t.Errorf("translator arguments = (%q, %q, %q), want (Haus, de, es)", tr.gotText, tr.gotSource, tr.gotTarget)
	}
	if store.saveTranslationCalls != 1 || store.savedTranslation != "casa" {
		t.Errorf("translation was not cached: calls=%d value=%q", store.saveTranslationCalls, store.savedTranslation)
	}
}

func TestGetOrTranslatePropagatesTranslationError(t *testing.T) {
	translateErr := errors.New("translation service unavailable")
	store := &fakeStore{translationErr: storage.ErrNotFound}
	tr := &fakeTranslator{err: translateErr}
	dict := &fakeDictionary{}
	processor := NewProcessor(store, dict, tr, "en")
	_, _, err := processor.getOrTranslate(context.Background(), "Haus", "de", "es")
	if !errors.Is(err, translateErr) {
		t.Fatalf("error = %v, want wrapped translation error", err)
	}
	if store.saveTranslationCalls != 0 {
		t.Errorf("saved failed translation %d times", store.saveTranslationCalls)
	}
}

func TestBuildAnkiNoteIncludesArticleAndAllFields(t *testing.T) {
	entry := importer.WordOccurrence{
		Vocabulary: importer.VocabularyEntry{Word: "Haus"},
		Book:       importer.Book{Title: "German Stories"},
		Context:    "Das Haus ist groß.",
	}
	definition := &dictionary.Definition{Word: "Haus", Meaning: "Gebäude", PartOfSpeech: "Substantiv", Article: "das"}
	got := buildAnkiNote(entry, definition, "edificio", "La casa es grande.", "casa")
	want := exporter.AnkiNote{
		Word: "das Haus", Definition: "Gebäude", PartOfSpeech: "Substantiv",
		Sentence: "Das Haus ist groß.", Translation: "casa",
		SentenceTranslation: "La casa es grande.", DefinitionTranslation: "edificio", Book: "German Stories",
	}
	if got != want {
		t.Errorf("buildAnkiNote() = %#v, want %#v", got, want)
	}
}

func TestBuildAnkiNoteHandlesMissingDefinition(t *testing.T) {
	entry := importer.WordOccurrence{Vocabulary: importer.VocabularyEntry{Word: "unbekannt"}}
	got := buildAnkiNote(entry, nil, "", "sentence translation", "unknown")
	if got.Word != "unbekannt" {
		t.Errorf("Word = %q, want original Kindle word", got.Word)
	}
	if got.Definition != "" || got.PartOfSpeech != "" {
		t.Errorf("missing definition fields should be empty: %#v", got)
	}
}

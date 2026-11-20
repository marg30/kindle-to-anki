package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/marg30/kindle-to-anki/internal/database"
	"github.com/marg30/kindle-to-anki/internal/dictionary"
	"github.com/marg30/kindle-to-anki/internal/exporter"
	"github.com/marg30/kindle-to-anki/internal/importer"
	"github.com/marg30/kindle-to-anki/internal/storage"
	"github.com/marg30/kindle-to-anki/internal/translator"
)

func buildAnkiNote(
	entry importer.WordOccurrence,
	definition *dictionary.Definition,
) exporter.AnkiNote {
	word := definition.Word

	if definition.Article != "" {
		word = definition.Article + " " + word
	}

	return exporter.AnkiNote{
		Word:         word,
		Definition:   definition.Meaning,
		PartOfSpeech: definition.PartOfSpeech,
		Sentence:     entry.Context,
		Book:         entry.Book.Title,
	}
}

func processVocabulary(
	ctx context.Context,
	store storage.VocabularyStore,
	dict dictionary.Dictionary,
	word string,
) (*dictionary.Definition, error) {
	// Retrieve or save definitions.

	storedDefinition, err := store.GetDefinition(ctx, word)
	if err != nil && !errors.Is(err, storage.ErrNotFound) {
		log.Printf("Could not retrieve definition for %q: %v", word, err)
	}

	if storedDefinition != nil {
		log.Printf("Definition for %q found in local store.", word)
		return storedDefinition, nil
	}
	definition, err := dict.Lookup(ctx, word)

	if err != nil {
		if errors.Is(err, dictionary.ErrNotFound) {
			log.Printf("%s: No definition found.\n", word)
			return nil, nil
		}

		log.Printf("Could not look up %q: %v", word, err)
		return nil, err
	}
	err = store.SaveDefinition(ctx, word, *definition)
	if err != nil {
		log.Printf("Could not save definition for %q: %v", word, err)
	}

	return definition, nil
}

func main() {
	dbPath := flag.String("db", "", "Path to Kindle vocab.db")
	outputPath := flag.String("output", "vocabulary.tsv", "Path to output TSV file")
	flag.Parse()

	if *dbPath == "" {
		fmt.Fprintln(os.Stderr, "Usage: go run ./cmd/app -db /path/to/vocab.db")
		os.Exit(1)
	}

	ctx := context.Background()

	dbVocab, err := database.OpenSQLite(ctx, "vocabulary.db", "rwc")
	if err != nil {
		log.Fatal(err)
	}
	defer dbVocab.Close()

	if err := storage.Migrate(ctx, dbVocab); err != nil {
		log.Fatal(err)
	}

	store := storage.NewSQLiteStore(dbVocab)

	db, err := database.OpenSQLite(ctx, *dbPath, "ro")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	entries, err := importer.Import(ctx, db)
	if err != nil {
		log.Fatalf("importing vocabulary: %v", err)
	}

	fmt.Printf("Imported %d vocabulary occurrences.\n\n", len(entries))

	dict := dictionary.DwdsDictionary{}

	ankiNotes := make([]exporter.AnkiNote, 0, len(entries))

	translator := translator.NewGoogleTranslator(ctx)

	for i, entry := range entries {

		fmt.Printf("%d. Processing word: %s with context: %s\n", i+1, entry.Vocabulary.Word, entry.Context)

		translated_context, err := translator.Translate(ctx, entry.Context, "de", "en")
		if err != nil {
			log.Printf("translating context for word '%s': %v", entry.Vocabulary.Word, err)
		} else {
			log.Printf("Translated context for word '%s': %s", entry.Vocabulary.Word, translated_context)
		}

		definition, err := processVocabulary(ctx, store, dict, entry.Vocabulary.Word)
		if err != nil || definition == nil {
			log.Printf("processing vocabulary for word '%s': %v", entry.Vocabulary.Word, err)
			continue
		}

		ankiNote := buildAnkiNote(entry, definition)
		ankiNotes = append(ankiNotes, ankiNote)
		fmt.Printf("%d. %s: %s (%s)\n", i+1, ankiNote.Word, ankiNote.Definition, ankiNote.PartOfSpeech)

		time.Sleep(100 * time.Millisecond)

		if i >= 9 {
			fmt.Println("... (truncated output)")
			break
		}
	}
	err = exporter.ExportTSV(ankiNotes, *outputPath)
	if err != nil {
		log.Fatalf("exporting to TSV: %v", err)
	}
}

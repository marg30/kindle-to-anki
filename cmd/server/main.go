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
)

func buildAnkiNote(
	entry importer.WordOccurrence,
	definition *dictionary.Definition,
) exporter.AnkiNote {
	return exporter.AnkiNote{
		Word:         definition.Word,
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
	definition, err := dict.Lookup(ctx, word)

	if err != nil {
		if errors.Is(err, dictionary.ErrNotFound) {
			fmt.Printf("%s: No definition found.\n", word)
			return nil, nil
		}

		log.Printf("Could not look up %q: %v", word, err)
		return nil, err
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

	for i, entry := range entries {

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

		err = exporter.ExportTSV(ankiNotes, *outputPath)
		if err != nil {
			log.Fatalf("exporting to TSV: %v", err)
		}
	}
}

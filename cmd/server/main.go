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
)

func buildAnkiNote(
	entry importer.WordOccurrence,
	definition *dictionary.Definition,
) exporter.AnkiNote {
	return exporter.AnkiNote{
		Word:         entry.Vocabulary.Word,
		Definition:   definition.Meaning,
		PartOfSpeech: definition.PartOfSpeech,
		Sentence:     entry.Context,
		Book:         entry.Book.Title,
	}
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

	db, err := database.OpenSQLite(ctx, *dbPath)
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
		definition, err := dict.Lookup(ctx, entry.Vocabulary.Word)

		if err != nil {
			if errors.Is(err, dictionary.ErrNotFound) {
				fmt.Printf("%s: No definition found.\n", entry.Vocabulary.Word)
				continue
			}

			log.Printf("Could not look up %q: %v", entry.Vocabulary.Word, err)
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

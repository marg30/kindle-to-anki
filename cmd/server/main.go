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
	"github.com/marg30/kindle-to-anki/internal/importer"
)

func main() {
	dbPath := flag.String("db", "", "Path to Kindle vocab.db")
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

		fmt.Printf("%d. %s\n", i+1, definition.Word)
		fmt.Printf("   Definition: %s\n", definition.Meaning)
		fmt.Printf("   Part of speech: %s\n", definition.PartOfSpeech)
		fmt.Printf("   Context: %s\n\n", entry.Context)

		time.Sleep(100 * time.Millisecond)
	}
}

package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/marg30/kindle-to-anki/internal/app"
	"github.com/marg30/kindle-to-anki/internal/database"
	"github.com/marg30/kindle-to-anki/internal/dictionary"
	"github.com/marg30/kindle-to-anki/internal/importer"
	"github.com/marg30/kindle-to-anki/internal/storage"
	"github.com/marg30/kindle-to-anki/internal/translator"
)

func main() {
	start := time.Now()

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

	// Initialize dependencies.
	dict := dictionary.DwdsDictionary{}
	trans := translator.NewGoogleTranslator()

	processor := app.NewProcessor(store, dict, trans, "en")
	application := app.New(processor, *outputPath)

	if report, _, err := application.Run(ctx, entries); err != nil {
		log.Fatal(err)
	} else {
		report.Print()
	}

	elapsed := time.Since(start)
	log.Printf("Execution completed: %s", elapsed)
}

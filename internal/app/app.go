package app

import (
	"context"
	"log"

	"github.com/marg30/kindle-to-anki/internal/exporter"
	"github.com/marg30/kindle-to-anki/internal/importer"
)

type App struct {
	processor  *Processor
	outputPath string
}

func New(
	processor *Processor,
	outputPath string,
) *App {
	return &App{
		processor:  processor,
		outputPath: outputPath,
	}
}

func (a *App) Run(
	ctx context.Context,
	entries []importer.WordOccurrence,
) (Report, error) {
	notes := make([]exporter.AnkiNote, 0, len(entries))
	report := Report{}
	report.Occurrences = len(entries)

	for i, entry := range entries {
		note, stats, err := a.processor.Process(ctx, entry)
		report.addProcessStats(stats)
		if err != nil {
			log.Printf(
				"Could not process %q: %v",
				entry.Vocabulary.Word,
				err,
			)
			continue
		}

		report.Successful++

		notes = append(notes, note)

		log.Printf("Processed %d/%d: %s",
			i+1, len(entries), entry.Vocabulary.Word)
	}

	return report, exporter.ExportTSV(notes, a.outputPath)
}

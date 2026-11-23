package app

import (
	"context"
	"log"
	"sync"

	"github.com/marg30/kindle-to-anki/internal/exporter"
	"github.com/marg30/kindle-to-anki/internal/importer"
)

type App struct {
	processor  *Processor
	outputPath string
	workers    int
}

func New(
	processor *Processor,
	outputPath string,
) *App {
	return &App{
		processor:  processor,
		outputPath: outputPath,
		workers:    5,
	}
}

func (a *App) SetWorkers(n int) {
	if n > 0 {
		a.workers = n
	}
}

type job struct {
	index int
	entry importer.WordOccurrence
}

type result struct {
	index       int
	entry       importer.WordOccurrence
	note        exporter.AnkiNote
	stats       ProcessStats
	entryResult EntryResult
	err         error
}

type EntryResult struct {
	OriginalWord  string `json:"originalWord"`
	KindleLemma   string `json:"kindleLemma"`
	ResolvedLemma string `json:"resolvedLemma"`
	BookTitle     string `json:"bookTitle"`

	DictionaryFound  bool   `json:"dictionaryFound"`
	DictionaryMethod string `json:"dictionaryMethod"`

	TranslationCacheHits   int `json:"translationCacheHits"`
	TranslationAPIRequests int `json:"translationAPIRequests"`

	Successful bool   `json:"successful"`
	Error      string `json:"error,omitempty"`
}

func (a *App) Run(
	ctx context.Context,
	entries []importer.WordOccurrence,
) (Report, []EntryResult, error) {
	var report Report
	report.Occurrences = len(entries)

	if len(entries) == 0 {
		if err := exporter.ExportTSV(
			[]exporter.AnkiNote{},
			a.outputPath,
		); err != nil {
			return report, nil, err
		}

		return report, nil, nil
	}

	workers := a.workers
	if workers <= 0 {
		workers = 1
	}
	if workers > len(entries) {
		workers = len(entries)
	}

	jobs := make(chan job)
	results := make(chan result, len(entries))

	var wg sync.WaitGroup

	// Start workers.
	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for j := range jobs {
				note, stats, err := a.processor.Process(
					ctx,
					j.entry,
				)

				results <- result{
					index: j.index,
					entry: j.entry,
					note:  note,
					stats: stats,
					err:   err,
				}
			}
		}()
	}

	// Send jobs to workers.
	go func() {
		defer close(jobs)

		for i, entry := range entries {
			select {
			case jobs <- job{
				index: i,
				entry: entry,
			}:
			case <-ctx.Done():
				return
			}
		}
	}()

	// Close results after all workers finish.
	go func() {
		wg.Wait()
		close(results)
	}()

	// Keep notes in their original input order.
	notes := make([]exporter.AnkiNote, len(entries))
	successful := make([]bool, len(entries))
	entryResults := make([]EntryResult, len(entries))

	processed := 0

	// Collect results in the main goroutine.
	for res := range results {
		processed++

		report.addProcessStats(res.stats)
		BuildEntryResult(entryResults, res)

		if res.err != nil {
			report.Errors++

			log.Printf(
				"Could not process %q: %v",
				res.entry.Vocabulary.Word,
				res.err,
			)
		} else {
			report.Successful++
			notes[res.index] = res.note
			successful[res.index] = true
		}

		log.Printf(
			"Processed %d/%d: %s",
			processed,
			len(entries),
			res.entry.Vocabulary.Word,
		)
	}

	// Remove failed entries while preserving input order.
	exportedNotes := make(
		[]exporter.AnkiNote,
		0,
		report.Successful,
	)

	for i, note := range notes {
		if successful[i] {
			exportedNotes = append(exportedNotes, note)
		}
	}

	report.Notes = len(exportedNotes)

	if err := exporter.ExportTSV(
		exportedNotes,
		a.outputPath,
	); err != nil {
		return report, entryResults, err
	}

	if err := ctx.Err(); err != nil {
		return report, entryResults, err
	}

	return report, entryResults, nil
}

func BuildEntryResult(entryResults []EntryResult, res result) {
	entryResult := EntryResult{
		OriginalWord:  res.entry.Vocabulary.Word,
		KindleLemma:   res.entry.Vocabulary.Stem,
		ResolvedLemma: res.stats.ResolvedLemma,
		BookTitle:     res.entry.Book.Title,

		DictionaryFound:  !res.stats.DictionaryMiss,
		DictionaryMethod: res.stats.DictionaryMethod,

		TranslationCacheHits:   res.stats.TranslationCacheHits,
		TranslationAPIRequests: res.stats.TranslationAPIRequests,

		Successful: res.err == nil,
	}

	if res.err != nil {
		entryResult.Error = res.err.Error()
	}

	entryResults[res.index] = entryResult
}

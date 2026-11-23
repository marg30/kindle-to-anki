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
	index int
	entry importer.WordOccurrence
	note  exporter.AnkiNote
	stats ProcessStats
	err   error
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
	report := Report{
		Occurrences: len(entries),
	}

	if len(entries) == 0 {
		if err := a.exportNotes(nil); err != nil {
			return report, []EntryResult{}, err
		}

		return report, []EntryResult{}, nil
	}

	results := a.processEntries(ctx, entries)

	report, entryResults, notes := collectResults(
		len(entries),
		results,
	)

	if err := ctx.Err(); err != nil {
		return report, entryResults, err
	}

	if err := a.exportNotes(notes); err != nil {
		return report, entryResults, err
	}

	return report, entryResults, nil
}

func (a *App) processEntries(
	ctx context.Context,
	entries []importer.WordOccurrence,
) []result {
	workers := a.workerCount(len(entries))

	jobs := make(chan job)
	results := make(chan result, len(entries))

	var wg sync.WaitGroup

	// Start workers.
	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for j := range jobs {
				note, stats, err := a.processor.Process(ctx, j.entry)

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

	// Send jobs.
	go func() {
		defer close(jobs)

		for i, entry := range entries {
			select {
			case jobs <- job{index: i, entry: entry}:
			case <-ctx.Done():
				return
			}
		}
	}()

	// Close results once all workers finish.
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results.
	processedResults := make([]result, 0, len(entries))

	for res := range results {
		processedResults = append(processedResults, res)
	}

	return processedResults
}

func (a *App) workerCount(entryCount int) int {
	workers := a.workers

	if workers <= 0 {
		workers = 1
	}

	if workers > entryCount {
		workers = entryCount
	}

	return workers
}

func collectResults(
	entryCount int,
	results []result,
) (Report, []EntryResult, []exporter.AnkiNote) {
	report := Report{
		Occurrences: entryCount,
	}

	entryResults := make([]EntryResult, entryCount)

	// Keep notes in their original input order.
	notesByIndex := make([]exporter.AnkiNote, entryCount)
	successful := make([]bool, entryCount)

	for i, res := range results {
		report.addProcessStats(res.stats)

		entryResults[res.index] = buildEntryResult(res)

		if res.err != nil {
			report.Errors++

			log.Printf(
				"Could not process %q: %v",
				res.entry.Vocabulary.Word,
				res.err,
			)

			continue
		}

		report.Successful++
		notesByIndex[res.index] = res.note
		successful[res.index] = true

		log.Printf(
			"Processed %d/%d: %s",
			i+1,
			entryCount,
			res.entry.Vocabulary.Word,
		)
	}

	notes := make([]exporter.AnkiNote, 0, report.Successful)

	for i, note := range notesByIndex {
		if successful[i] {
			notes = append(notes, note)
		}
	}

	report.Notes = len(notes)

	return report, entryResults, notes
}

func (a *App) exportNotes(notes []exporter.AnkiNote) error {
	return exporter.ExportTSV(notes, a.outputPath)
}

func buildEntryResult(res result) EntryResult {
	entry := res.entry
	stats := res.stats

	entryResult := EntryResult{
		OriginalWord:  entry.Vocabulary.Word,
		KindleLemma:   entry.Vocabulary.Stem,
		ResolvedLemma: stats.ResolvedLemma,
		BookTitle:     entry.Book.Title,

		DictionaryFound:  stats.DictionaryFound,
		DictionaryMethod: stats.DictionaryMethod,

		TranslationCacheHits:   stats.TranslationCacheHits,
		TranslationAPIRequests: stats.TranslationAPIRequests,

		Successful: res.err == nil,
	}

	if res.err != nil {
		entryResult.Error = res.err.Error()
	}

	return entryResult
}

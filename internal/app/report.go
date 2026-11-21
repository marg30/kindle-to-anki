package app

import "fmt"

type Report struct {
	Occurrences            int
	Successful             int
	DictionaryMisses       int
	Errors                 int
	DefinitionCacheHits    int
	DefinitionAPIRequests  int
	TranslationCacheHits   int
	TranslationAPIRequests int
	Notes                  int
}

func (r *Report) Print() {
	fmt.Println("\n========================================")
	fmt.Println("         Kindle to Anki - Report")
	fmt.Println("========================================")

	fmt.Printf("Total occurrences:        %d\n", r.Occurrences)
	fmt.Printf("Successfully processed:   %d\n", r.Successful)
	fmt.Printf("Dictionary misses:        %d\n", r.DictionaryMisses)
	fmt.Printf("Processing errors:        %d\n", r.Errors)

	fmt.Println("----------------------------------------")
	fmt.Printf("Definition cache hits:    %d\n", r.DefinitionCacheHits)
	fmt.Printf("Definition API requests:  %d\n", r.DefinitionAPIRequests)
	fmt.Printf("Translation cache hits:   %d\n", r.TranslationCacheHits)
	fmt.Printf("Translation API requests: %d\n", r.TranslationAPIRequests)

	fmt.Println("----------------------------------------")
	fmt.Printf("Notes exported:           %d\n", r.Notes)
	fmt.Println("========================================")
}

func (r *Report) addProcessStats(s ProcessStats) {
	if s.DefinitionCacheHit {
		r.DefinitionCacheHits++
	}

	if s.DefinitionAPIRequest {
		r.DefinitionAPIRequests++
	}

	if s.DictionaryMiss {
		r.DictionaryMisses++
	}

	r.TranslationCacheHits += s.TranslationCacheHits
	r.TranslationAPIRequests += s.TranslationAPIRequests
}

type ProcessStats struct {
	DefinitionCacheHit   bool
	DefinitionAPIRequest bool
	DictionaryMiss       bool

	TranslationCacheHits   int
	TranslationAPIRequests int
}

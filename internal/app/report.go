package app

import "fmt"

type Report struct {
	Occurrences            int `json:"occurrences"`
	Successful             int `json:"successful"`
	DictionaryMisses       int `json:"dictionaryMisses"`
	Errors                 int `json:"errors"`
	DefinitionCacheHits    int `json:"definitionCacheHits"`
	DefinitionAPIRequests  int `json:"definitionAPIRequests"`
	TranslationCacheHits   int `json:"translationCacheHits"`
	TranslationAPIRequests int `json:"translationAPIRequests"`
	Notes                  int `json:"notes"`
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

	r.DefinitionAPIRequests += s.DefinitionAPIRequests

	if s.DictionaryMiss {
		r.DictionaryMisses++
	}

	r.TranslationCacheHits += s.TranslationCacheHits
	r.TranslationAPIRequests += s.TranslationAPIRequests
}

type ProcessStats struct {
	DefinitionCacheHit    bool
	DefinitionAPIRequests int

	DictionaryFound  bool
	DictionaryMiss   bool
	DictionaryMethod string
	ResolvedLemma    string

	TranslationCacheHits   int
	TranslationAPIRequests int
}

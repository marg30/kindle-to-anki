package exporter

import (
	"encoding/csv"
	"os"
)

type AnkiNote struct {
	Word                  string
	Definition            string
	PartOfSpeech          string
	Sentence              string
	Translation           string
	SentenceTranslation   string
	DefinitionTranslation string
	Book                  string
}

func ExportTSV(notes []AnkiNote, outputPath string) error {
	file, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	writer.Comma = '\t'

	// Write header
	header := []string{
		"Word",
		"Definition",
		"PartOfSpeech",
		"Sentence",
		"Translation",
		"SentenceTranslation",
		"DefinitionTranslation",
		"Book",
	}

	if err := writer.Write(header); err != nil {
		return err
	}

	// Write notes
	for _, note := range notes {
		record := []string{
			note.Word,
			note.Definition,
			note.PartOfSpeech,
			note.Sentence,
			note.Translation,
			note.SentenceTranslation,
			note.DefinitionTranslation,
			note.Book,
		}

		if err := writer.Write(record); err != nil {
			return err
		}
	}

	writer.Flush()

	return writer.Error()
}

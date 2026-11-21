package exporter

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func readTSV(t *testing.T, path string) [][]string {
	t.Helper()

	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("opening TSV file: %v", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.Comma = '\t'

	records, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("reading TSV file: %v", err)
	}

	return records
}

func TestExportTSV(t *testing.T) {
	t.Run("exports header and one note", func(t *testing.T) {
		outputPath := filepath.Join(t.TempDir(), "vocabulary.tsv")

		notes := []AnkiNote{
			{
				Word:                  "merkwürdig",
				Definition:            "strange, peculiar",
				PartOfSpeech:          "Adjective",
				Sentence:              "Das ist merkwürdig.",
				Translation:           "extraño",
				SentenceTranslation:   "Eso es extraño.",
				DefinitionTranslation: "raro, peculiar",
				Book:                  "German Stories",
			},
		}

		err := ExportTSV(notes, outputPath)
		if err != nil {
			t.Fatalf("ExportTSV() returned an error: %v", err)
		}

		got := readTSV(t, outputPath)

		want := [][]string{
			{"Word", "Definition", "PartOfSpeech", "Sentence", "Translation", "SentenceTranslation", "DefinitionTranslation", "Book"},
			{
				"merkwürdig",
				"strange, peculiar",
				"Adjective",
				"Das ist merkwürdig.",
				"extraño",
				"Eso es extraño.",
				"raro, peculiar",
				"German Stories",
			},
		}

		if !reflect.DeepEqual(got, want) {
			t.Errorf("ExportTSV() output mismatch:\ngot:  %#v\nwant: %#v", got, want)
		}
	})

	t.Run("exports multiple notes", func(t *testing.T) {
		outputPath := filepath.Join(t.TempDir(), "vocabulary.tsv")

		notes := []AnkiNote{
			{
				Word:                  "merkwürdig",
				Definition:            "strange",
				PartOfSpeech:          "Adjective",
				Sentence:              "Das ist merkwürdig.",
				Translation:           "extraño",
				SentenceTranslation:   "Eso es extraño.",
				DefinitionTranslation: "raro, peculiar",
				Book:                  "Book A",
			},
			{
				Word:                  "geheimnisvoll",
				Definition:            "mysterious",
				PartOfSpeech:          "Adjective",
				Sentence:              "Es war geheimnisvoll.",
				Translation:           "misterioso",
				SentenceTranslation:   "Era misterioso.",
				DefinitionTranslation: "que tiene misterio",
				Book:                  "Book B",
			},
		}

		err := ExportTSV(notes, outputPath)
		if err != nil {
			t.Fatalf("ExportTSV() returned an error: %v", err)
		}

		got := readTSV(t, outputPath)

		if len(got) != 3 {
			t.Fatalf("expected 3 rows (header + 2 notes), got %d", len(got))
		}

		if got[1][0] != "merkwürdig" {
			t.Errorf("first note word = %q, want %q", got[1][0], "merkwürdig")
		}

		if got[2][0] != "geheimnisvoll" {
			t.Errorf("second note word = %q, want %q", got[2][0], "geheimnisvoll")
		}
	})

	t.Run("preserves special characters", func(t *testing.T) {
		outputPath := filepath.Join(t.TempDir(), "vocabulary.tsv")

		notes := []AnkiNote{
			{
				Word:                  "Beispiel",
				Definition:            "An example, with a comma",
				PartOfSpeech:          "Noun",
				Sentence:              "First line.\nSecond line.\nThird line.",
				Translation:           "example",
				SentenceTranslation:   "A translation\twith a tab",
				DefinitionTranslation: "A translated definition",
				Book:                  `A book called "Stories"`,
			},
		}

		err := ExportTSV(notes, outputPath)
		if err != nil {
			t.Fatalf("ExportTSV() returned an error: %v", err)
		}

		got := readTSV(t, outputPath)

		want := []string{
			"Beispiel",
			"An example, with a comma",
			"Noun",
			"First line.\nSecond line.\nThird line.",
			"example",
			"A translation\twith a tab",
			"A translated definition",
			`A book called "Stories"`,
		}

		if !reflect.DeepEqual(got[1], want) {
			t.Errorf("special characters were not preserved:\ngot:  %#v\nwant: %#v", got[1], want)
		}
	})

	t.Run("exports header when notes are empty", func(t *testing.T) {
		outputPath := filepath.Join(t.TempDir(), "vocabulary.tsv")

		err := ExportTSV([]AnkiNote{}, outputPath)
		if err != nil {
			t.Fatalf("ExportTSV() returned an error: %v", err)
		}

		got := readTSV(t, outputPath)

		want := [][]string{
			{"Word", "Definition", "PartOfSpeech", "Sentence", "Translation", "SentenceTranslation", "DefinitionTranslation", "Book"},
		}

		if !reflect.DeepEqual(got, want) {
			t.Errorf("ExportTSV() output mismatch:\ngot:  %#v\nwant: %#v", got, want)
		}
	})

	t.Run("returns error for invalid output path", func(t *testing.T) {
		outputPath := filepath.Join(t.TempDir(), "nonexistent", "vocabulary.tsv")

		err := ExportTSV([]AnkiNote{}, outputPath)

		if err == nil {
			t.Fatal("expected an error for an invalid output path, got nil")
		}
	})
}

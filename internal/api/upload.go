package api

import (
	"context"
	"database/sql"
	"fmt"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/marg30/kindle-to-anki/internal/app"
	"github.com/marg30/kindle-to-anki/internal/database"
	"github.com/marg30/kindle-to-anki/internal/dictionary"
	"github.com/marg30/kindle-to-anki/internal/importer"
	"github.com/marg30/kindle-to-anki/internal/storage"
	"github.com/marg30/kindle-to-anki/internal/translator"
)

const maxUploadSize = 50 << 20 // 50 MB

type BookPreview struct {
	ID              string `json:"id"`
	Title           string `json:"title"`
	Authors         string `json:"authors"`
	Language        string `json:"language"`
	VocabularyCount int    `json:"vocabularyCount"`
	OccurrenceCount int    `json:"occurrenceCount"`
}

type BooksPreviewResponse struct {
	UploadID   string        `json:"uploadId"`
	TotalBooks int           `json:"totalBooks"`
	Books      []BookPreview `json:"books"`
}

type ProcessRequest struct {
	BookIDs        []string `json:"bookIds" binding:"required,min=1"`
	TargetLanguage string   `json:"targetLanguage" binding:"required"`
}

type UploadHandler struct {
	uploadDir string
	exportDir string
}

func NewUploadHandler(uploadDir string) *UploadHandler {
	return &UploadHandler{
		uploadDir: uploadDir,
		exportDir: filepath.Join(filepath.Dir(uploadDir), "exports"),
	}
}

type UploadResponse struct {
	UploadID        string `json:"uploadId"`
	Filename        string `json:"filename"`
	OccurrenceCount int    `json:"occurrenceCount"`
}

func (h *UploadHandler) Upload(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(
		c.Writer,
		c.Request.Body,
		maxUploadSize,
	)

	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "A database file is required.",
		})
		return
	}

	if err := os.MkdirAll(h.uploadDir, 0750); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not create upload directory.",
		})
		return
	}

	uploadID := uuid.NewString()
	filename := filepath.Base(fileHeader.Filename)
	path := filepath.Join(h.uploadDir, uploadID+".db")

	if err := c.SaveUploadedFile(fileHeader, path); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not save uploaded file.",
		})
		return
	}

	occurrences, err := validateAndImport(c.Request.Context(), path)
	if err != nil {
		os.Remove(path)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, UploadResponse{
		UploadID:        uploadID,
		Filename:        filename,
		OccurrenceCount: len(occurrences),
	})
}

func validateAndImport(
	ctx context.Context,
	path string,
) ([]importer.WordOccurrence, error) {
	db, err := database.OpenSQLite(ctx, path, "ro")
	if err != nil {
		return nil, fmt.Errorf("could not open database: %w", err)
	}
	defer db.Close()

	requiredTables := []string{"WORDS", "LOOKUPS", "BOOK_INFO"}

	for _, table := range requiredTables {
		var name string
		err := db.QueryRowContext(ctx, `
			SELECT name
			FROM sqlite_master
			WHERE type = 'table' AND name = ?
		`, table).Scan(&name)

		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("not a valid Kindle database: missing table %s", table)
		}
		if err != nil {
			return nil, fmt.Errorf("could not inspect database: %w", err)
		}
	}

	occurrences, err := importer.Import(ctx, db)
	if err != nil {
		return nil, fmt.Errorf("could not import Kindle vocabulary: %w", err)
	}

	if len(occurrences) == 0 {
		return nil, fmt.Errorf("no vocabulary occurrences were found")
	}

	return occurrences, nil
}

func (h *UploadHandler) PreviewBooks(c *gin.Context) {
	uploadID, err := uuid.Parse(c.Param("uploadId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid upload ID.",
		})
		return
	}

	path := filepath.Join(h.uploadDir, uploadID.String()+".db")

	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Uploaded database not found.",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not access uploaded database.",
		})
		return
	}

	db, err := database.OpenSQLite(c.Request.Context(), path, "ro")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not open uploaded database.",
		})
		return
	}
	defer db.Close()

	books, err := importer.ListBooks(c.Request.Context(), db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not retrieve books.",
		})
		return
	}

	previews := make([]BookPreview, 0, len(books))

	for _, book := range books {
		previews = append(previews, BookPreview{
			ID:              book.ID,
			Title:           book.Title,
			Authors:         book.Authors,
			Language:        book.Language,
			VocabularyCount: book.VocabularyCount,
			OccurrenceCount: book.OccurrenceCount,
		})
	}

	c.JSON(http.StatusOK, BooksPreviewResponse{
		UploadID:   uploadID.String(),
		TotalBooks: len(previews),
		Books:      previews,
	})
}

func (h *UploadHandler) StartProcess(c *gin.Context) {

	ctx := c.Request.Context()

	uploadID, err := uuid.Parse(c.Param("uploadId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid upload ID.",
		})
		return
	}
	var request ProcessRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid processing request.",
		})
		return
	}

	if err := validateTargetLanguage(request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Check uploaded database.
	path := filepath.Join(h.uploadDir, uploadID.String()+".db")

	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Uploaded database not found.",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not access uploaded database.",
		})
		return
	}

	db, err := database.OpenSQLite(ctx, path, "ro")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not open uploaded database.",
		})
		return
	}
	defer db.Close()

	bookIDS, err := validateBookIDs(c.Request.Context(), db, request.BookIDs)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Import selected occurrences.
	entries, err := importer.ImportBooks(ctx, db, bookIDS)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not import selected books.",
		})
		return
	}

	if len(entries) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "No vocabulary occurrences found.",
		})
		return
	}

	jobID := uuid.New()

	// Open vocabulary cache database.
	dbVocab, err := database.OpenSQLite(ctx, "vocabulary.db", "rwc")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not open vocabulary cache.",
		})
		return
	}
	defer dbVocab.Close()

	if err := storage.Migrate(ctx, dbVocab); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not initialize vocabulary cache.",
		})
		return
	}

	store := storage.NewSQLiteStore(dbVocab)
	dict := dictionary.DwdsDictionary{}
	trans := translator.NewGoogleTranslator()

	processor := app.NewProcessor(store, dict, trans, request.TargetLanguage)

	if err := os.MkdirAll(h.exportDir, 0750); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not create export directory.",
		})
		return
	}

	outputPath := filepath.Join(
		h.exportDir,
		jobID.String()+".tsv",
	)

	application := app.New(processor, outputPath)

	report, entryResults, err := application.Run(ctx, entries)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Vocabulary processing failed.",
		})
		return
	}

	report.Print()

	c.JSON(http.StatusOK, gin.H{
		"message":     "Vocabulary processed successfully.",
		"jobId":       jobID.String(),
		"report":      report,
		"results":     entryResults,
		"downloadUrl": "/api/exports/" + jobID.String() + "/download",
	})

}

func (h *UploadHandler) DownloadExport(c *gin.Context) {
	jobID, err := uuid.Parse(c.Param("jobId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid job ID.",
		})
		return
	}

	filename := jobID.String() + ".tsv"
	path := filepath.Join(h.exportDir, filename)

	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Export file not found.",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not access export file.",
		})
		return
	}

	c.FileAttachment(path, "kindle-to-anki.tsv")
}

func validateBookIDs(ctx context.Context, db *sql.DB, bookIDs []string) ([]string, error) {
	books, err := importer.ListBooks(ctx, db)
	if err != nil {
		return nil, err
	}

	availableIDs := make(map[string]bool, len(books))

	for _, book := range books {
		availableIDs[book.ID] = true
	}

	seenIDs := make(map[string]bool)

	for _, bookID := range bookIDs {
		if !availableIDs[bookID] {
			return nil, fmt.Errorf("Book ID %q does not exist.", bookID)
		}
		seenIDs[bookID] = true
	}
	return slices.Collect(maps.Keys(seenIDs)), nil
}

func validateTargetLanguage(request ProcessRequest) error {
	if request.TargetLanguage != "es" &&
		request.TargetLanguage != "en" {
		return fmt.Errorf("Unsupported target language: %s.", request.TargetLanguage)
	}
	return nil
}

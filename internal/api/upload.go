package api

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/marg30/kindle-to-anki/internal/database"
	"github.com/marg30/kindle-to-anki/internal/importer"
)

const maxUploadSize = 50 << 20 // 50 MB

type UploadHandler struct {
	uploadDir string
}

func NewUploadHandler(uploadDir string) *UploadHandler {
	return &UploadHandler{
		uploadDir: uploadDir,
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

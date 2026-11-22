package api

import "github.com/gin-gonic/gin"

func SetupRouter(handler *Handler, uploadHandler *UploadHandler) *gin.Engine {
	router := gin.Default()

	api := router.Group("/api")
	{
		api.GET("/health", handler.Health)
		api.POST("/uploads", uploadHandler.Upload)
		api.GET("/uploads/:uploadId/books", uploadHandler.PreviewBooks)
		api.POST("/uploads/:uploadId/process", uploadHandler.StartProcess)
		api.GET("exports/:jobId/download", uploadHandler.DownloadExport)
		// api.GET("/jobs/:id", handler.GetJob)
		// api.GET("/jobs/:id/events", handler.StreamJobEvents)
		// api.GET("/jobs/:id/export", handler.DownloadExport)
	}

	return router
}

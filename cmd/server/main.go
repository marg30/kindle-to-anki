package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/marg30/kindle-to-anki/internal/api"
)

func main() {
	gin.SetMode(gin.ReleaseMode)

	handler := api.NewHandler()
	uploadHandler := api.NewUploadHandler("data/uploads")

	router := api.SetupRouter(handler, uploadHandler)

	log.Println("Server listening on http://localhost:8080")

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}

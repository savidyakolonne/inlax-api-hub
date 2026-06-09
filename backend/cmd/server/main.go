package main

import (
	"github.com/savidyakolonne/inlax-api-hub/internal/api"
	"github.com/savidyakolonne/inlax-api-hub/internal/config"
	"github.com/savidyakolonne/inlax-api-hub/internal/database"

	"github.com/gin-gonic/gin"
)

func main() {
	config.LoadConfig()
	database.Connect()

	r := gin.Default()

	api.SetupRoutes(r)

	r.Run(":8080")
}

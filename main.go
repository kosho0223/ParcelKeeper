package main

import (
	"parcelkeeper/database"
	"parcelkeeper/handler"
	"parcelkeeper/migration"
	"time"

	"github.com/gin-contrib/cors"

	"github.com/gin-gonic/gin"
)

func main() {
	database.SetDB()
	migration.Migrate()

	r := gin.Default()
	// CORS設定
	r.Use(cors.New(cors.Config{
		AllowAllOrigins: true,
		AllowMethods:    []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:    []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:   []string{"Content-Length"},
		MaxAge:          12 * time.Hour,
	}))

	r.Static("/css", "./frontend/css")
	r.Static("/js", "./frontend/js")
	r.GET("/", func(c *gin.Context) {
		c.File("./frontend/html/index.html")
	})

	r.GET("/parcels", handler.GetParcels)
	r.GET("/parcels/:id", handler.GetParcelByID)
	r.POST("/parcels", handler.CreateParcel)
	r.PUT("/parcels/:id", handler.UpdateParcel)
	r.DELETE("/parcels/:id", handler.DeleteParcel)
	r.Run(":8080")
}

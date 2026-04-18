package main

import (
	"log"

	"iot-ultrasonik-server/config"
	"iot-ultrasonik-server/handler"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)


func main() {
	_ = godotenv.Load()
	config.ConnectDB()

	r := gin.Default()

    // → aktifkan CORS
    r.Use(cors.New(cors.Config{
        AllowOrigins:     []string{"*"},          // atau list origin spesifik
        AllowMethods:     []string{"GET", "POST"},
        AllowHeaders:     []string{"Origin", "Content-Type"},
    }))
	
	r.POST("/api/ultra", handler.UltraHandler)
	r.GET("/api/ultra/latest", handler.UltraLatest)

	log.Println("🚀  ultra‑server running on :8081")
	log.Fatal(r.Run(":8081"))
}

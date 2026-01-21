package main

import (
	"holiday-api/data"
	"holiday-api/handler"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	years := data.GetDynamicYears()
	log.Printf("Loading holiday data for years: %v", years)
	if err := data.LoadHolidayData(years); err != nil {
		log.Fatalf("Failed to load holiday data: %v", err)
	}
	log.Println("Holiday data loaded successfully")

	data.StartScheduledUpdate()
	log.Println("Scheduled daily update started")

	r := gin.Default()
	r.GET("/api/holiday", handler.HolidayHandler)

	log.Println("Starting server on :8006")
	if err := r.Run(":8006"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

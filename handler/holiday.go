package handler

import (
	"holiday-api/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func HolidayHandler(c *gin.Context) {
	date := c.Query("date")
	if date == "" {
		c.String(http.StatusBadRequest, "date parameter is required")
		return
	}

	schedule := c.Query("schedule")
	result, err := service.IsHolidayWithSchedule(date, schedule)
	if err != nil {
		c.String(http.StatusBadRequest, err.Error())
		return
	}

	c.String(http.StatusOK, strconv.Itoa(result))
}

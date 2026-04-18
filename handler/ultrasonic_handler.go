package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"iot-ultrasonik-server/model"
)

func UltraHandler(c *gin.Context) {
	distStr := c.PostForm("distance_cm")
	angleStr := c.PostForm("servo_angle")

	d, err1 := strconv.ParseFloat(distStr, 64)
	a64, err2 := strconv.ParseInt(angleStr, 10, 32)
	if err1 != nil || err2 != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid data"})
		return
	}
	data := model.UltraData{Distance: d, Angle: int(a64)}
	if err := model.InsertUltra(data); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "saved"})
}

func UltraLatest(c *gin.Context) {
	data, err := model.GetLatestUltra()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
}
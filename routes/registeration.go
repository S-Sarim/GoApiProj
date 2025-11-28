package routes

import (
	"strconv"

	"github.com/S-Sarim/GoApiProj/models"
	"github.com/gin-gonic/gin"
)

func registerForEvent(c *gin.Context) {
	eventId, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid event ID"})
		return
	}
	userId := c.GetInt64("userId")
	event, err := models.GetEventByID(eventId)
	if err != nil {
		c.JSON(500, gin.H{"error": "No such event"})
		return
	}
	err = event.Register(userId)
	if err != nil {
		c.JSON(500, gin.H{"error": "Error registering for event"})
		return
	}
	c.JSON(201, gin.H{"message": "Registered successfully"})
}

func cancelRegistration(c *gin.Context) {
	userId := c.GetInt64("userId")
	eventId, err := strconv.ParseInt(c.Param("id"), 10, 64)

	var event models.Event
	event.ID = eventId
	err = event.Unregister(userId)
	if err != nil {
		c.JSON(500, gin.H{"error": "Error cancelling registration"})
		return
	}
	c.JSON(200, gin.H{"message": "Registration cancelled successfully"})
}

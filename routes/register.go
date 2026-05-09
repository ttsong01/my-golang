// file này chứa các route liên quan đến việc đăng ký và hủy đăng ký sự kiện.

package routes

import (
	"net/http"
	"project/go/tts/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

func registerForEvent(context *gin.Context) {
	userID := context.GetInt64("userID")
	eventID, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse event id."})
		return
	}

	event, err := models.GetEventByID(eventID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not fetch event."})
		return
	}
	// Proceed with registration logic

	err = event.Register(userID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not register user for event."})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "User registered for event successfully."})
}

func cancelRegistration(context *gin.Context) {
	// Lấy userID từ context (được set bởi middleware Authenticate) và eventID từ URL parameter,
	// sau đó gọi phương thức CancelRegistration của event để hủy đăng ký cho người dùng.
	userID := context.GetInt64("userID")
	eventID, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse event id."})
		return
	}

	var event models.Event
	event.ID = eventID
	err = event.CancelRegistration(userID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not cancel registration for event."})
		return
	}
	context.JSON(http.StatusOK, gin.H{"message": "Cancelled!."})
}

// File này đăng ký tất cả các routes (đường dẫn) của ứng dụng, bao gồm routes cho users và events.
// Copilot-generated
// ghi lai cac duong dan ma chung ta co trong ung dung nay
package routes

import (
	"project/go/tts/middlewares"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(server *gin.Engine) {
	server.GET("/events", getEvents)    // GET, POST, PUT, PATCH, DELETE
	server.GET("/events/:id", getEvent) // /events/1, /events/5

	// dùng để tạo ra một nhóm các routes có chung đặc điểm là "/"
	authenticated := server.Group("/")
	// Sử dụng middleware Authenticate cho tất cả các routes trong nhóm authenticated để đảm bảo rằng người dùng phải được xác thực mới có thể truy cập.
	authenticated.Use(middlewares.Authenticate)
	authenticated.POST("/events", createEvent)
	authenticated.PUT("/events/:id", updateEvent)
	authenticated.DELETE("/events/:id", deleteEvent)
	authenticated.POST("/events/:id/register", registerForEvent)
	authenticated.DELETE("/events/:id/register", cancelRegistration)

	// server.POST("/events", middlewares.Authenticate, createEvent)
	// server.PUT("/events/:id", updateEvent)
	// server.DELETE("/events/:id", deleteEvent)
	server.POST("/signup", signup)
	server.POST("/login", login)
}

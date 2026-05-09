package main

// File này là entry point của ứng dụng, khởi tạo database và server Gin.
// Copilot-generated
import (
	db "project/go/tts/DB"
	"project/go/tts/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	db.InitDB()
	server := gin.Default()
	routes.RegisterRoutes(server)

	server.Run(":8080") // localhost:8080
}

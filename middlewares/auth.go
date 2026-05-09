// File này chứa middleware để xác thực JWT token cho các endpoint cần bảo mật.
// Copilot-generated
// dung de xac thuc nguoi dung

package middlewares

import (
	"net/http"
	"project/go/tts/utils"

	"github.com/gin-gonic/gin"
)

// Authenticate là một middleware function được sử dụng để xác thực JWT token trong header
//
//	của request. Nếu token hợp lệ, nó sẽ trích xuất userId và lưu vào context để các handler
//
// tiếp theo có thể sử dụng. Nếu token không hợp lệ hoặc không có token, middleware sẽ trả về
// lỗi 401 Unauthorized.
func Authenticate(context *gin.Context) {
	token := context.Request.Header.Get("Authorization")
	if token == "" {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Not authorized."})
		return
	}
	userId, err := utils.VerifyToken(token)
	if err != nil {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Not authorized."})
		return
	}
	context.Set("user_id", userId)
	context.Next()
}

package V1routes

// user routes chỉ chứa router thuộc user
import (
	V1handler "user-management-api/internal/handler/V1"

	"github.com/gin-gonic/gin"
)

type UserRoutes struct {
	hdler *V1handler.UserHandler
}

func NewUserRoutes(h *V1handler.UserHandler) *UserRoutes {
	return &UserRoutes{
		hdler: h,
	}
}

func (r *UserRoutes) RegisterRoutes(router *gin.RouterGroup) {
	user := router.Group("/users")
	{
		user.GET("/", r.hdler.GetUsers)
		user.POST("/", r.hdler.CreateUser)
		user.GET("/:uuid", r.hdler.GetUserByUUID)
		user.PUT("/:uuid", r.hdler.UpdateUser)
		user.DELETE("/:uuid", r.hdler.DeleteUser)
		user.GET("/testpanic", r.hdler.TestPanic)
	}
}

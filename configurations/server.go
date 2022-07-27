package configurations

import (
	"gitlab.com/alegent/welsh-academy/constants"
	"gitlab.com/alegent/welsh-academy/middlewares"
	"net/http"

	"github.com/gin-gonic/gin"
	"gitlab.com/alegent/welsh-academy/users"
	"gorm.io/gorm"
)

func WelshServer(db *gorm.DB) *gin.Engine {
	server := gin.Default()

	server.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "UP"})
	})

	database := server.Group("", func(ctx *gin.Context) {
		ctx.Set(constants.CtxDb, db)
	})

	authenticated := database.Group("", middlewares.Authentication(db))

	{
		group := authenticated.Group("/users")
		group.POST(
			"",
			middlewares.Role(false, users.Admin),
			middlewares.RequestBind[users.NewUserRequest],
			users.NewUser,
		)

		group = group.Group(
			"",
			middlewares.UriBind[users.User],
			middlewares.Role(true, users.Admin),
		)

		group.GET("/:id", users.GetUser)
		group.DELETE("/:id", users.DeleteUser)
		group.PUT("/:id", middlewares.RequestBind[users.UpdateUserRequest], users.UpdateUser)
	}

	return server
}

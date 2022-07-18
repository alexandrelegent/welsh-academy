package configurations

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gitlab.com/alegent/welsh-academy/users"
)

func WelshServer() *gin.Engine {
	server := gin.Default()

	server.POST("/users", users.NewUser)
	server.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"status": "UP",
		})
	})

	return server

}

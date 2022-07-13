package users

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gitlab.com/alegent/welsh-academy/mistake"
	"gitlab.com/alegent/welsh-academy/utils"
)

func NewUser(ctx *gin.Context) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Role     *Role  `json:"role"`
	}

	if err := ctx.BindJSON(req); err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, mistake.New(http.StatusBadRequest))
		return
	}

	ctx.JSON(http.StatusCreated, UserResponse{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Username:  req.Username,
		Role:      utils.Default(req.Role, Basic),
	})
}

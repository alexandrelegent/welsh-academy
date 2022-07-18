package users

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gitlab.com/alegent/welsh-academy/mistake"
)

func NewUser(ctx *gin.Context) {
	var req NewUserRequest

	if err := ctx.BindJSON(&req); err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, mistake.New(http.StatusBadRequest))
		return
	}

    if req.Role == "" {
        req.Role = Basic
    }

	ctx.JSON(http.StatusCreated, UserResponse{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Username:  req.Username,
		Role:      req.Role,
	})
}

package users

import (
	"errors"
	"gitlab.com/alegent/welsh-academy/constants"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gitlab.com/alegent/welsh-academy/mistake"
	"gitlab.com/alegent/welsh-academy/utils"
	"gorm.io/gorm"
)

const (
	HashPass = 100
	HashSalt = "9664661c-eafc-49a7-a4c0-1dbe3f8164d8"
)

func GetUser(ctx *gin.Context) {
	var request User
	db := utils.ContextGetT[gorm.DB](ctx, constants.CtxDb)

	if err := ctx.ShouldBindUri(&request); err != nil {
		ctx.JSON(http.StatusNotFound, mistake.New(http.StatusNotFound))
		return
	}

	var user User
	db = db.Where(request).First(&user)

	if errors.Is(db.Error, gorm.ErrRecordNotFound) {
		ctx.JSON(http.StatusNotFound, mistake.New(http.StatusNotFound))
		return
	}

	if db.Error != nil {
		ctx.JSON(http.StatusInternalServerError, mistake.New(http.StatusInternalServerError))
		return
	}

	ctx.JSON(http.StatusOK, UserResponse{
		ID:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Username:  user.Username,
		Role:      user.Role,
	})
}

func NewUser(ctx *gin.Context) {
	var req NewUserRequest
	var details []mistake.MistakeDetail
	db := utils.ContextGetT[gorm.DB](ctx, constants.CtxDb)

	if err := ctx.BindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, mistake.New(http.StatusBadRequest))
		return
	}

	if req.Username == "" {
		details = append(details, mistake.MistakeDetail{
			Error:       "INVALID_USERNAME",
			Description: "username should not be empty or invalid",
			Field: func() *string {
				field := "username"
				return &field
			}(),
		})
	}

	if req.Password == "" {
		details = append(details, mistake.MistakeDetail{
			Error:       "INVALID_PASSWORD",
			Description: "password should not be empty or invalid",
			Field: func() *string {
				field := "password"
				return &field
			}(),
		})
	}

	if len(details) != 0 {
		ctx.JSON(http.StatusBadRequest, mistake.New(http.StatusBadRequest, details...))
		return
	}

	if req.Role == "" {
		req.Role = Basic
	}

	user := User{
		ID:        uuid.NewString(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		DeletedAt: gorm.DeletedAt{},
		Username:  req.Username,
		Password:  utils.MultipassHash(HashSalt+req.Password, HashPass),
		Role:      req.Role,
	}

	if err := db.Create(&user).Error; err != nil {
		log.Println("an error occurred while saving user", err)
		ctx.JSON(http.StatusInternalServerError, mistake.New(http.StatusInternalServerError))
		return
	}

	ctx.JSON(http.StatusCreated, UserResponse{
		ID:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Username:  user.Username,
		Role:      user.Role,
	})
}

func UpdateUser(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, UserResponse{})
}

func DeleteUser(ctx *gin.Context) {
	ctx.Status(http.StatusNoContent)
}

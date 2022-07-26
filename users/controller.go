package users

import (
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

func NewUser(ctx *gin.Context) {
	var req NewUserRequest
	var details []mistake.MistakeDetail

	anydb, _ := ctx.Get("db")
	db := anydb.(*gorm.DB)

	if err := ctx.BindJSON(&req); err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, mistake.New(http.StatusBadRequest))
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
		ctx.AbortWithStatusJSON(http.StatusBadRequest, mistake.New(http.StatusBadRequest, details...))
		return
	}

	if req.Role == "" {
		req.Role = Basic
	}

	user := User{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		DeletedAt: gorm.DeletedAt{},
		Username:  req.Username,
		Password:  utils.MultipassHash(HashSalt+req.Password, HashPass),
		Role:      req.Role,
	}

	if err := db.Create(&user).Error; err != nil {
		log.Println("an error occured while saving user", err)
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, mistake.New(http.StatusInternalServerError))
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

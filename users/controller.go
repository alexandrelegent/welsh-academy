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

func GetUser(ctx *gin.Context) {
	user := utils.ContextGetT[User](ctx, "welsh_uri_bind")
	ctx.JSON(http.StatusOK, UserResponseFromUser(user))
}

func NewUser(ctx *gin.Context) {
	var req NewUserRequest
	var details []mistake.MistakeDetail
	db := *utils.ContextGetT[*gorm.DB](ctx, "welsh_db")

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

	ctx.JSON(http.StatusCreated, UserResponseFromUser(&user))
}

func UpdateUser(ctx *gin.Context) {
	var request UpdateUserRequest
	db := *utils.ContextGetT[*gorm.DB](ctx, "welsh_db")
	authenticated := utils.ContextGetT[User](ctx, "welsh_user")
	user := utils.ContextGetT[User](ctx, "welsh_uri_bind")

	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, mistake.New(http.StatusBadRequest))
		return
	}

	if request.Password != nil {
		user.Password = utils.MultipassHash(HashSalt+*request.Password, HashPass)
	}

	if request.Role != nil {
		if authenticated.Role != Admin {
			ctx.JSON(http.StatusForbidden, mistake.New(http.StatusForbidden))
			return
		}

		user.Role = *request.Role
	}

	if db.Save(&user).Error != nil {
		ctx.JSON(http.StatusInternalServerError, mistake.New(http.StatusInternalServerError))
		return
	}

	ctx.JSON(http.StatusOK, UserResponseFromUser(user))
}

func DeleteUser(ctx *gin.Context) {
	db := *utils.ContextGetT[*gorm.DB](ctx, "welsh_db")
	user := utils.ContextGetT[User](ctx, "welsh_uri_bind")

	if db.Delete(&user).Error != nil {
		ctx.JSON(http.StatusInternalServerError, mistake.New(http.StatusInternalServerError))
		return
	}

	ctx.Status(http.StatusNoContent)
}

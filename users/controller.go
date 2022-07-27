package users

import (
	"gitlab.com/alegent/welsh-academy/constants"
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
	user := utils.ContextGet[User](ctx, constants.CtxUriBind)
	ctx.JSON(http.StatusOK, UserResponseFromUser(user))
}

func NewUser(ctx *gin.Context) {
	var details []mistake.MistakeDetail
	db := *utils.ContextGet[*gorm.DB](ctx, constants.CtxDb)
	request := utils.ContextGet[NewUserRequest](ctx, constants.CtxRequestBind)

	if request.Username == "" {
		details = append(details, mistake.MistakeDetail{
			Error:       "INVALID_USERNAME",
			Description: "username should not be empty or invalid",
			Field: func() *string {
				field := "username"
				return &field
			}(),
		})
	}

	if request.Password == "" {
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
		utils.ContextAbortWithMistake(ctx, http.StatusBadRequest, details...)
		return
	}

	if request.Role == "" {
		request.Role = Basic
	}

	user := User{
		ID:        uuid.NewString(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		DeletedAt: gorm.DeletedAt{},
		Username:  request.Username,
		Password:  utils.MultipassHash(HashSalt+request.Password, HashPass),
		Role:      request.Role,
	}

	if err := db.Create(&user).Error; err != nil {
		utils.ContextAbortWithError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, UserResponseFromUser(&user))
}

func UpdateUser(ctx *gin.Context) {
	db := *utils.ContextGet[*gorm.DB](ctx, constants.CtxDb)
	authenticated := utils.ContextGet[User](ctx, constants.CtxUser)
	user := utils.ContextGet[User](ctx, constants.CtxUriBind)
	request := utils.ContextGet[UpdateUserRequest](ctx, constants.CtxRequestBind)

	if request.Password != nil {
		user.Password = utils.MultipassHash(HashSalt+*request.Password, HashPass)
	}

	if request.Role != nil {
		if authenticated.Role != Admin {
			utils.ContextAbortWithMistake(ctx, http.StatusForbidden)
			return
		}

		user.Role = *request.Role
	}

	if err := db.Save(&user).Error; err != nil {
		utils.ContextAbortWithError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, UserResponseFromUser(user))
}

func DeleteUser(ctx *gin.Context) {
	db := *utils.ContextGet[*gorm.DB](ctx, constants.CtxDb)
	user := utils.ContextGet[User](ctx, constants.CtxUriBind)

	if err := db.Delete(&user).Error; err != nil {
		utils.ContextAbortWithError(ctx, err)
		return
	}

	ctx.Status(http.StatusNoContent)
}

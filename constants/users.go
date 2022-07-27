// Package constants
// This package won't exist in a "standard" application, because everything will have been configured directly in db.
// This is here uniquely because it's a technical test, that needs some data to be quickly up and running.
// It's also make testing incredibly easy, which time saved on my hand
package constants

import (
	"time"

	"github.com/google/uuid"
	"gitlab.com/alegent/welsh-academy/users"
	"gorm.io/gorm"
)

const (
	Password     = "password"
	HashPassword = "f1d0ab3e5d677dbf3839e506c95e9a35c657e99ae500a739475e6fbc4d3367fe3864966b040089059876befe188394343a60ef8bf807470cdfa5089a86f758ac"
)

var AdminUser = users.User{
	ID:        uuid.NewString(),
	CreatedAt: time.Now(),
	UpdatedAt: time.Now(),
	DeletedAt: gorm.DeletedAt{},
	Username:  "admin",
	Password:  HashPassword,
	Role:      users.Admin,
}

var CheddarLoverUser = users.User{
	ID:        uuid.NewString(),
	CreatedAt: time.Now(),
	UpdatedAt: time.Now(),
	DeletedAt: gorm.DeletedAt{},
	Username:  "cheddar_lover",
	Password:  HashPassword,
	Role:      users.CheddarLover,
}

var BasicUser = users.User{
	ID:        uuid.NewString(),
	CreatedAt: time.Now(),
	UpdatedAt: time.Now(),
	DeletedAt: gorm.DeletedAt{},
	Username:  "basic",
	Password:  HashPassword,
	Role:      users.Basic,
}

package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Role string

const (
	RoleUser      Role = "user"
	RoleModerator Role = "moderator"
	RoleAdmin     Role = "admin"
)

type User struct {
	ID        primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Email     string             `json:"email" bson:"email" validate:"required,email"`
	Password  string             `json:"-" bson:"password"`
	FirstName string             `json:"firstName" bson:"first_name" validate:"required"`
	LastName  string             `json:"lastName" bson:"last_name" validate:"required"`
	Role      Role               `json:"role" bson:"role" validate:"required,oneof=user moderator admin"`
	CreatedAt time.Time          `json:"createdAt" bson:"created_at"`
	UpdatedAt time.Time          `json:"updatedAt" bson:"updated_at"`
	DeletedAt *time.Time         `json:"deletedAt,omitempty" bson:"deleted_at,omitempty"`
	Rating    int                `json:"rating,omitempty" bson:"-"` // Rating is calculated on demand and not stored in the database
}

type UserCreate struct {
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,min=8"`
	FirstName string `json:"firstName" validate:"required"`
	LastName  string `json:"lastName" validate:"required"`
}

type UserUpdate struct {
	FirstName *string `json:"firstName,omitempty" validate:"required"`
	LastName  *string `json:"lastName,omitempty" validate:"required"`
}

type UserPasswordUpdate struct {
	CurrentPassword string `json:"currentPassword" validate:"required"`
	NewPassword     string `json:"newPassword" validate:"required,min=8"`
}

type UserRoleUpdate struct {
	Role Role `json:"role" validate:"required,oneof=user moderator admin"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

type PaginatedUsers struct {
	Users      []User `json:"users"`
	TotalCount int64  `json:"totalCount"`
	Page       int64  `json:"page"`
	PageSize   int64  `json:"pageSize"`
	TotalPages int64  `json:"totalPages"`
}

type PaginationParams struct {
	Page     int64
	PageSize int64
}

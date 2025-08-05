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

type CacheableUser struct {
	ID        primitive.ObjectID `json:"id"`
	FirstName string             `json:"firstName"`
	LastName  string             `json:"lastName"`
	Role      Role               `json:"role"`
	CreatedAt time.Time          `json:"createdAt"`
	UpdatedAt time.Time          `json:"updatedAt"`
	Rating    int                `json:"rating,omitempty"`
}

func (u *User) ToCacheable() *CacheableUser {
	return &CacheableUser{
		ID:        u.ID,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Role:      u.Role,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
		Rating:    u.Rating,
	}
}

type CacheableUsersList struct {
	Users      []CacheableUser `json:"users"`
	TotalCount int64           `json:"totalCount"`
	Page       int64           `json:"page"`
	PageSize   int64           `json:"pageSize"`
	TotalPages int64           `json:"totalPages"`
}

func (p *PaginatedUsers) ToCacheable() *CacheableUsersList {
	cacheableUsers := make([]CacheableUser, len(p.Users))
	for i, user := range p.Users {
		cacheableUsers[i] = *user.ToCacheable()
	}
	return &CacheableUsersList{
		Users:      cacheableUsers,
		TotalCount: p.TotalCount,
		Page:       p.Page,
		PageSize:   p.PageSize,
		TotalPages: p.TotalPages,
	}
}

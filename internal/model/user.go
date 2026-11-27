package model

import "time"

type HealthResponse struct {
	Status string `json:"status" example:"ok"`
}

type ErrorResponse struct {
	Error string `json:"error" example:"user not found"`
}

type UserWrite struct {
	Name               string  `json:"name" example:"Ana Silva"`
	Email              string  `json:"email" example:"ana@email.com"`
	Password           string  `json:"password" example:"senha123"`
	Phone              *string `json:"phone" example:"11999999999"`
	Username           *string `json:"username" example:"ana"`
	Role               *string `json:"role" example:"USER"`
	Status             *string `json:"status" example:"ACTIVE"`
	MustChangePassword *bool   `json:"mustChangePassword" example:"true"`
	CPF                *string `json:"cpf" example:"12345678901"`
}

type UserPatch struct {
	Name               *string `json:"name" example:"Ana Silva"`
	Email              *string `json:"email" example:"ana@email.com"`
	Password           *string `json:"password" example:"senha123"`
	Phone              *string `json:"phone" example:"11999999999"`
	Username           *string `json:"username" example:"ana"`
	Role               *string `json:"role" example:"USER"`
	Status             *string `json:"status" example:"ACTIVE"`
	MustChangePassword *bool   `json:"mustChangePassword" example:"false"`
	CPF                *string `json:"cpf" example:"12345678901"`
}

type User struct {
	ID                 string    `json:"id"`
	Name               string    `json:"name"`
	Email              string    `json:"email"`
	Phone              *string   `json:"phone"`
	Username           *string   `json:"username"`
	Role               string    `json:"role"`
	Status             string    `json:"status"`
	MustChangePassword bool      `json:"mustChangePassword"`
	CPF                *string   `json:"cpf"`
	CreatedAt          time.Time `json:"createdAt"`
	UpdatedAt          time.Time `json:"updatedAt"`
}

type UserCreate struct {
	Name               string
	Email              string
	PasswordHash       string
	Phone              *string
	Username           *string
	Role               string
	Status             string
	MustChangePassword bool
	CPF                *string
}

type UserUpdate struct {
	Name               *string
	Email              *string
	PasswordHash       *string
	Phone              *string
	PhoneSet           bool
	Username           *string
	UsernameSet        bool
	Role               *string
	Status             *string
	MustChangePassword *bool
	CPF                *string
	CPFSet             bool
}

package model

import "time"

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

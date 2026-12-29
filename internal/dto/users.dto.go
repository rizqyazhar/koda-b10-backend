package dto

type Users struct {
	Name     string `json:"name" validate:"required"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=16"`
}

type UpdateUser struct {
	Fullname string `json:"fullname" binding:"required,min=3"`
	Email    string `json:"email" binding:"required,email"`
}
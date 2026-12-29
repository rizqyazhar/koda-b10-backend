package dto

type Users struct {
	Fullname string `json:"fullname" validate:"required"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=16"`
}

type UpdateUser struct {
	Fullname *string `json:"fullname" binding:"omitempty,min=3"`
	Password *string `json:"password" binding:"omitempty,min=8,max=16"`
}
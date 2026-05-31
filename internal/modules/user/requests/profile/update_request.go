package profile

type UpdateRequest struct {
	Name                 string `form:"name" binding:"required,min=3,max=50"`
	Email                string `form:"email" binding:"required,email"`
	Password             string `form:"password" binding:"omitempty,min=8"`
	PasswordConfirmation string `form:"password_confirmation"`
}


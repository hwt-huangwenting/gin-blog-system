package auth

type RegisterRequest struct {
	Name     string `form:"name" binding:"required,min=3,max=50"`
	Email    string `form:"email" binding:"required,email"`
	Password string `form:"password" binding:"required,len=8"`
}

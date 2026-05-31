package articles

type UpdateRequest struct {
	Title       string `form:"title" binding:"required,min=3,max=100"`
	Content     string `form:"content" binding:"required,min=8,max=60000"`
	DeleteFiles []uint `form:"delete_files[]"`
}

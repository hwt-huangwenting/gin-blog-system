package comments

type StoreRequest struct {
    Content string `form:"content" binding:"required,min=1,max=1000"`
} 
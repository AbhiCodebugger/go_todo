package dto

type CreateTodoRequest struct {
	Title       string `json:"title" binding:"required"` // Cannot be empty, Gin validates this automatically
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
	Favourite   bool   `json:"favourite"`
}

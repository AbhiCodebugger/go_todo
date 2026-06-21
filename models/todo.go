package models

type Todo struct {
	ID          uint   `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
	Favourite   bool   `json:"favourite"`
	CreatedBy   string `json:"created_by"`
	UserId      uint   `json:"user_id"`
}

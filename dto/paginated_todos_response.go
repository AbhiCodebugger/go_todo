package dto

import "todo/models"

type PaginatedTodoResponse struct {
	Data       []models.Todo `json:"data"`
	Page       int           `json:"page"`
	Limit      int           `json:"limit"`
	Total      int64         `json:"total"`
	TotalPages int           `json:"total_pages"`
}

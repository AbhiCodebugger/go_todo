package utils

import (
	"strconv"
	"todo/dto"

	"github.com/gin-gonic/gin"
)

func GetPagination(c *gin.Context) dto.PaginationRequest {
	pageStr := c.Query("page")
	limitStr := c.Query("limit")

	page := 1
	limit := 10

	if pageStr != "" {
		parsedPage, err := strconv.Atoi(pageStr)
		if err == nil {
			page = parsedPage
		}
	}
	if limitStr != "" {
		parsedLimit, err := strconv.Atoi(limitStr)
		if err == nil {
			limit = parsedLimit
		}
	}
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	return dto.PaginationRequest{
		Limit: limit,
		Page:  page,
	}
}

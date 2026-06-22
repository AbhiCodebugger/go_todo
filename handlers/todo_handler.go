package handlers

import (
	"fmt"
	"math"
	"net/http"
	"strconv"
	"todo/dto"
	internalerror "todo/internal_error"
	"todo/services"
	"todo/utils"

	"github.com/gin-gonic/gin"
)

type TodoHandler struct {
	service *services.TodoService
}

func NewTodoHandler(service *services.TodoService) *TodoHandler {
	return &TodoHandler{
		service: service,
	}
}

func (h *TodoHandler) GetTodos(c *gin.Context) {
	userID, exist := c.Get("user_id")
	if !exist {
		c.Error(internalerror.ErrUnauthorized)
		return
	}
	currentUserId := userID.(uint)

	paginatedRequest := utils.GetPagination(c)

	todos, total, err := h.service.GetTodos(currentUserId, paginatedRequest.Page, paginatedRequest.Limit)
	if err != nil {
		c.Error(err)
		return
	}
	totalPages := int(math.Ceil(float64(total) / float64(paginatedRequest.Limit)))
	response := dto.PaginatedTodoResponse{
		Data:       dto.ToTodoResponses(todos),
		Page:       paginatedRequest.Page,
		Limit:      paginatedRequest.Limit,
		Total:      total,
		TotalPages: totalPages,
	}

	utils.Success(c, http.StatusOK, response)
}

func (h *TodoHandler) CreateTodo(c *gin.Context) {
	var request dto.CreateTodoRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(
			http.StatusBadRequest, gin.H{
				"message": err.Error(),
			},
		)
		return
	}
	userID, exist := c.Get("user_id")
	if !exist {
		c.Error(internalerror.ErrUnauthorized)
		return
	}

	currentUserId := userID.(uint)

	fmt.Println("Userid", userID)
	todo, err := h.service.CreateTodo(
		request.Title, request.Description, currentUserId,
	)
	if err != nil {
		c.Error(err)
		return
	}
	response := dto.ToTodoResponse(todo)

	utils.Success(c, http.StatusCreated, response)
}

func (h *TodoHandler) GetTodoByID(c *gin.Context) {

	userId, exist := c.Get("user_id")

	if !exist {
		c.Error(internalerror.ErrUnauthorized)
		return
	}

	currentUserId := userId.(uint)

	idParam := c.Param("id")

	id, err := strconv.ParseInt(
		idParam, 10, 64,
	)
	if err != nil {
		c.Error(err)
		return
	}

	todo, err := h.service.GetTodoByID(uint(id), currentUserId)

	if err != nil {
		c.Error(err)
		return
	}
	response := dto.ToTodoResponse(todo)
	utils.Success(c, http.StatusOK, response)
}

func (h *TodoHandler) UpdateTodo(c *gin.Context) {

	userId, exist := c.Get("user_id")
	if !exist {
		c.Error(internalerror.ErrUnauthorized)
		return
	}
	currentUserId := userId.(uint)

	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid todo id",
		})
		return
	}
	var request dto.UpdateTodoRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}
	todo, err := h.service.UpdateTodo(
		uint(id),
		request.Title,
		request.Description,
		request.Completed,
		request.Favourite,
		currentUserId,
	)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "Todo not found",
		})
		return
	}
	res := dto.ToTodoResponse(todo)

	utils.Success(c, http.StatusOK, res)
}

func (h *TodoHandler) DeleteTodo(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid todo id",
		})
		return
	}
	userId, exit := c.Get("user_id")
	if !exit {
		c.Error(internalerror.ErrUnauthorized)
		return
	}
	uid := userId.(uint)
	err = h.service.DeleteTodo(uint(id), uid)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "Todo not found",
		})
		return
	}
	utils.Message(c, http.StatusOK, "todo deleted successfully")
}

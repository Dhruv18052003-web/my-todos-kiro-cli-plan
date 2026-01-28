package http

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yourusername/todo-app/internal/adapters/http/middleware"
	"github.com/yourusername/todo-app/internal/domain"
	"github.com/yourusername/todo-app/internal/ports"
	"github.com/yourusername/todo-app/internal/usecases"
)

type TodoHandler struct {
	createUseCase *usecases.CreateTodoUseCase
	getUseCase    *usecases.GetTodoUseCase
	listUseCase   *usecases.ListTodosUseCase
	updateUseCase *usecases.UpdateTodoUseCase
	deleteUseCase *usecases.DeleteTodoUseCase
}

func NewTodoHandler(
	createUseCase *usecases.CreateTodoUseCase,
	getUseCase *usecases.GetTodoUseCase,
	listUseCase *usecases.ListTodosUseCase,
	updateUseCase *usecases.UpdateTodoUseCase,
	deleteUseCase *usecases.DeleteTodoUseCase,
) *TodoHandler {
	return &TodoHandler{
		createUseCase: createUseCase,
		getUseCase:    getUseCase,
		listUseCase:   listUseCase,
		updateUseCase: updateUseCase,
		deleteUseCase: deleteUseCase,
	}
}

type CreateTodoRequest struct {
	Title       string  `json:"title" binding:"required"`
	Description string  `json:"description"`
	Status      string  `json:"status"`
	Priority    string  `json:"priority"`
	CategoryID  *string `json:"category_id"`
	DueDate     *string `json:"due_date"`
}

type UpdateTodoRequest struct {
	Title       string  `json:"title" binding:"required"`
	Description string  `json:"description"`
	Status      string  `json:"status" binding:"required"`
	Priority    string  `json:"priority" binding:"required"`
	CategoryID  *string `json:"category_id"`
	DueDate     *string `json:"due_date"`
}

type TodoResponse struct {
	ID          string  `json:"id"`
	UserID      string  `json:"user_id"`
	CategoryID  *string `json:"category_id"`
	Title       string  `json:"title"`
	Description *string `json:"description"`
	Status      string  `json:"status"`
	Priority    string  `json:"priority"`
	DueDate     *string `json:"due_date"`
	CompletedAt *string `json:"completed_at"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

func (h *TodoHandler) Create(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req CreateTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	status := domain.StatusPending
	if req.Status != "" {
		status = domain.TodoStatus(req.Status)
	}

	priority := domain.PriorityMedium
	if req.Priority != "" {
		priority = domain.TodoPriority(req.Priority)
	}

	var categoryID *uuid.UUID
	if req.CategoryID != nil && *req.CategoryID != "" {
		id, err := uuid.Parse(*req.CategoryID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category ID"})
			return
		}
		categoryID = &id
	}

	var dueDate *time.Time
	if req.DueDate != nil && *req.DueDate != "" {
		parsed, err := time.Parse(time.RFC3339, *req.DueDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid due date format"})
			return
		}
		dueDate = &parsed
	}

	todo, err := h.createUseCase.Execute(c.Request.Context(), userID, req.Title, req.Description, status, priority, categoryID, dueDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create todo"})
		return
	}

	c.JSON(http.StatusCreated, h.mapToResponse(todo))
}

func (h *TodoHandler) Get(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	todoID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid todo ID"})
		return
	}

	todo, err := h.getUseCase.Execute(c.Request.Context(), todoID, userID)
	if err != nil {
		switch err {
		case domain.ErrTodoNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
		case domain.ErrUnauthorized:
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		}
		return
	}

	c.JSON(http.StatusOK, h.mapToResponse(todo))
}

func (h *TodoHandler) List(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	filters := ports.TodoFilters{}

	// Parse status filter
	if status := c.Query("status"); status != "" {
		s := domain.TodoStatus(status)
		filters.Status = &s
	}

	// Parse priority filter
	if priority := c.Query("priority"); priority != "" {
		p := domain.TodoPriority(priority)
		filters.Priority = &p
	}

	// Parse category_id filter
	if categoryID := c.Query("category_id"); categoryID != "" {
		id, err := uuid.Parse(categoryID)
		if err == nil {
			filters.CategoryID = &id
		}
	}

	// Parse search query
	if search := c.Query("search"); search != "" {
		filters.Search = search
	}

	todos, err := h.listUseCase.Execute(c.Request.Context(), userID, filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list todos"})
		return
	}

	response := make([]TodoResponse, len(todos))
	for i, todo := range todos {
		response[i] = h.mapToResponse(todo)
	}

	c.JSON(http.StatusOK, response)
}

func (h *TodoHandler) Update(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	todoID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid todo ID"})
		return
	}

	var req UpdateTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var categoryID *uuid.UUID
	if req.CategoryID != nil && *req.CategoryID != "" {
		id, err := uuid.Parse(*req.CategoryID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category ID"})
			return
		}
		categoryID = &id
	}

	var dueDate *time.Time
	if req.DueDate != nil && *req.DueDate != "" {
		parsed, err := time.Parse(time.RFC3339, *req.DueDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid due date format"})
			return
		}
		dueDate = &parsed
	}

	todo, err := h.updateUseCase.Execute(c.Request.Context(), todoID, userID, req.Title, req.Description, domain.TodoStatus(req.Status), domain.TodoPriority(req.Priority), categoryID, dueDate)
	if err != nil {
		switch err {
		case domain.ErrTodoNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
		case domain.ErrUnauthorized:
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		}
		return
	}

	c.JSON(http.StatusOK, h.mapToResponse(todo))
}

func (h *TodoHandler) Delete(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	todoID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid todo ID"})
		return
	}

	if err := h.deleteUseCase.Execute(c.Request.Context(), todoID, userID); err != nil {
		switch err {
		case domain.ErrTodoNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
		case domain.ErrUnauthorized:
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Todo deleted successfully"})
}

func (h *TodoHandler) mapToResponse(todo *domain.Todo) TodoResponse {
	resp := TodoResponse{
		ID:        todo.ID.String(),
		UserID:    todo.UserID.String(),
		Title:     todo.Title,
		Status:    string(todo.Status),
		Priority:  string(todo.Priority),
		CreatedAt: todo.CreatedAt.Format(time.RFC3339),
		UpdatedAt: todo.UpdatedAt.Format(time.RFC3339),
	}

	if todo.CategoryID != nil {
		catID := todo.CategoryID.String()
		resp.CategoryID = &catID
	}

	if todo.Description != nil {
		resp.Description = todo.Description
	}

	if todo.DueDate != nil {
		dueDate := todo.DueDate.Format(time.RFC3339)
		resp.DueDate = &dueDate
	}

	if todo.CompletedAt != nil {
		completedAt := todo.CompletedAt.Format(time.RFC3339)
		resp.CompletedAt = &completedAt
	}

	return resp
}

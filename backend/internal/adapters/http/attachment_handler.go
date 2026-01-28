package http

import (
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yourusername/todo-app/internal/adapters/http/middleware"
	"github.com/yourusername/todo-app/internal/domain"
	"github.com/yourusername/todo-app/internal/usecases"
)

type AttachmentHandler struct {
	uploadUseCase   *usecases.UploadAttachmentUseCase
	listUseCase     *usecases.ListAttachmentsUseCase
	downloadUseCase *usecases.DownloadAttachmentUseCase
	deleteUseCase   *usecases.DeleteAttachmentUseCase
	maxUploadSize   int64
}

func NewAttachmentHandler(
	uploadUseCase *usecases.UploadAttachmentUseCase,
	listUseCase *usecases.ListAttachmentsUseCase,
	downloadUseCase *usecases.DownloadAttachmentUseCase,
	deleteUseCase *usecases.DeleteAttachmentUseCase,
	maxUploadSize int64,
) *AttachmentHandler {
	return &AttachmentHandler{
		uploadUseCase:   uploadUseCase,
		listUseCase:     listUseCase,
		downloadUseCase: downloadUseCase,
		deleteUseCase:   deleteUseCase,
		maxUploadSize:   maxUploadSize,
	}
}

type AttachmentResponse struct {
	ID               string `json:"id"`
	TodoID           string `json:"todo_id"`
	Filename         string `json:"filename"`
	OriginalFilename string `json:"original_filename"`
	FileSize         int64  `json:"file_size"`
	MimeType         string `json:"mime_type"`
	CreatedAt        string `json:"created_at"`
}

func (h *AttachmentHandler) Upload(c *gin.Context) {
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

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File is required"})
		return
	}
	defer func() { _ = file.Close() }()

	if header.Size > h.maxUploadSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File too large"})
		return
	}

	data, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read file"})
		return
	}

	attachment, err := h.uploadUseCase.Execute(c.Request.Context(), todoID, userID, header.Filename, header.Header.Get("Content-Type"), data)
	if err != nil {
		switch err {
		case domain.ErrTodoNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
		case domain.ErrUnauthorized:
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload attachment"})
		}
		return
	}

	c.JSON(http.StatusCreated, h.mapToResponse(attachment))
}

func (h *AttachmentHandler) List(c *gin.Context) {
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

	attachments, err := h.listUseCase.Execute(c.Request.Context(), todoID, userID)
	if err != nil {
		switch err {
		case domain.ErrTodoNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
		case domain.ErrUnauthorized:
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list attachments"})
		}
		return
	}

	response := make([]AttachmentResponse, len(attachments))
	for i, attachment := range attachments {
		response[i] = h.mapToResponse(attachment)
	}

	c.JSON(http.StatusOK, response)
}

func (h *AttachmentHandler) Download(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	attachmentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid attachment ID"})
		return
	}

	attachment, data, err := h.downloadUseCase.Execute(c.Request.Context(), attachmentID, userID)
	if err != nil {
		switch err {
		case domain.ErrAttachmentNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "Attachment not found"})
		case domain.ErrUnauthorized:
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to download attachment"})
		}
		return
	}

	c.Header("Content-Disposition", "attachment; filename="+attachment.OriginalFilename)
	c.Data(http.StatusOK, attachment.MimeType, data)
}

func (h *AttachmentHandler) Delete(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	attachmentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid attachment ID"})
		return
	}

	if err := h.deleteUseCase.Execute(c.Request.Context(), attachmentID, userID); err != nil {
		switch err {
		case domain.ErrAttachmentNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "Attachment not found"})
		case domain.ErrUnauthorized:
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete attachment"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Attachment deleted successfully"})
}

func (h *AttachmentHandler) mapToResponse(attachment *domain.Attachment) AttachmentResponse {
	return AttachmentResponse{
		ID:               attachment.ID.String(),
		TodoID:           attachment.TodoID.String(),
		Filename:         attachment.Filename,
		OriginalFilename: attachment.OriginalFilename,
		FileSize:         attachment.FileSize,
		MimeType:         attachment.MimeType,
		CreatedAt:        attachment.CreatedAt.Format(time.RFC3339),
	}
}

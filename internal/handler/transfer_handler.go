package handler

import (
	"net/http"
	"wallet-transfer-assignment/internal/models"

	"wallet-transfer-assignment/internal/service"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *service.TransferService
}

func NewHandler(s *service.TransferService) *Handler {
	return &Handler{s}
}

func (h *Handler) CreateTransfer(c *gin.Context) {
	var req models.TransferRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.service.CreateTransfer(c, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

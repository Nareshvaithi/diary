package handler

import (
	"net/http"

	"github.com/Nareshvaithi/diary/internal/models"

	"github.com/gin-gonic/gin"
)

func (h *Handler) Register(ctx *gin.Context) {
	var req models.RegisterRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}

	exist, err := h.Repo.UserAlreadyExists(ctx, req.Email)
	if err != nil {
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if exist {
		ctx.JSON(400, gin.H{"error": "user already exists"})
		return
	}

	if err := h.Repo.AddUser(ctx, &req); err != nil {
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "user register successfully"})
}

package handler

import (
	"net/http"
	"time"

	"github.com/Nareshvaithi/diary/internal/models"
	"github.com/Nareshvaithi/diary/internal/repository"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	Repo *repository.Repository
}

func NewHandlers(repo *repository.Repository) *Handler {
	return &Handler{
		Repo: repo,
	}
}

func (h *Handler) Check(ctx *gin.Context) {
	ctx.JSON(200, gin.H{
		"message": "Hello World",
	})
}

func (h *Handler) AddDiary(ctx *gin.Context) {
	var diary models.Diary
	if err := ctx.ShouldBindJSON(&diary); err != nil {
		ctx.JSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}

	currentDate := time.Now().Truncate(24 * time.Hour)

	diaryDate := diary.Date.Truncate(24 * time.Hour)

	if diaryDate.After(currentDate) {
		ctx.JSON(400, gin.H{
			"error": "Date cannot be in the future",
		})
		return
	}

	err := h.Repo.WriteDiary(ctx, &diary)
	if err != nil {
		ctx.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Diary added successfully",
	})
}

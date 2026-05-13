package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"homework-correction-service/internal/models"
	"homework-correction-service/internal/repository"
	"homework-correction-service/internal/service"
)

// Handler HTTP请求处理器
type Handler struct {
	repo        *repository.Repository
	jobProcessor *service.JobProcessor
}

// NewHandler 创建Handler
func NewHandler(repo *repository.Repository, jobProcessor *service.JobProcessor) *Handler {
	return &Handler{
		repo:        repo,
		jobProcessor: jobProcessor,
	}
}

// SubmitJob 提交作业
func (h *Handler) SubmitJob(c *gin.Context) {
	var req SubmitJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: "请求参数格式错误",
		})
		return
	}

	// 验证图片参数
	imageURL := req.ImageURL
	if imageURL == "" && req.ImageBase64 == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "missing_image",
			Message: "必须提供图片URL或Base64编码",
		})
		return
	}
	
	// 如果提供了Base64，暂不支持，返回错误
	if imageURL == "" && req.ImageBase64 != "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "not_supported",
			Message: "暂不支持Base64图片，请使用图片URL",
		})
		return
	}

	// 创建作业
	job := &models.Job{
		ID:       uuid.New().String(),
		ImageURL: imageURL,
		Status:   models.JobStatusProcessing,
	}

	if err := h.repo.CreateJob(c, job); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "internal_error",
			Message: "创建作业失败",
		})
		return
	}

	// 异步处理作业
	go func() {
		if err := h.jobProcessor.ProcessJob(c, job.ID); err != nil {
			// 记录错误，但不返回给用户
			// 用户可以通过查询接口获取状态
		}
	}()

	c.JSON(http.StatusOK, SubmitJobResponse{
		JobID: job.ID,
	})
}

// GetJob 查询作业状态
func (h *Handler) GetJob(c *gin.Context) {
	jobID := c.Param("id")
	if jobID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "missing_job_id",
			Message: "缺少作业ID",
		})
		return
	}

	job, err := h.repo.GetJob(c, jobID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error:   "not_found",
			Message: "作业不存在",
		})
		return
	}

	c.JSON(http.StatusOK, JobResponse{
		ID:                 job.ID,
		ImageURL:           job.ImageURL,
		Status:             job.Status,
		TotalQuestions:     job.TotalQuestions,
		CompletedQuestions: job.CompletedQuestions,
		TotalScore:         job.TotalScore,
		CorrectCount:       job.CorrectCount,
		CreatedAt:          job.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:          job.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	})
}

// GetQuestions 查询作业的题目列表
func (h *Handler) GetQuestions(c *gin.Context) {
	jobID := c.Param("id")
	if jobID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "missing_job_id",
			Message: "缺少作业ID",
		})
		return
	}

	// 先检查作业是否存在
	_, err := h.repo.GetJob(c, jobID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error:   "not_found",
			Message: "作业不存在",
		})
		return
	}

	questions, err := h.repo.GetQuestionsByJobID(c, jobID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "internal_error",
			Message: "查询题目失败",
		})
		return
	}

	resp := make([]QuestionResponse, len(questions))
	for i, q := range questions {
		resp[i] = QuestionResponse{
			ID:             q.ID,
			QuestionNumber: q.QuestionNumber,
			QuestionType:   q.QuestionType,
			QuestionText:   q.QuestionText,
			UserAnswer:     q.UserAnswer,
			StandardAnswer: q.StandardAnswer,
			IsCorrect:      q.IsCorrect,
			Score:          q.Score,
			FullScore:      q.FullScore,
			Feedback:       q.Feedback,
			Status:         q.Status,
			ErrorMessage:   q.ErrorMessage,
		}
	}

	c.JSON(http.StatusOK, resp)
}

// Health 健康检查
func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
	})
}

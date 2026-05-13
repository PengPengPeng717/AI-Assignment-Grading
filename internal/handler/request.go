package handler

// SubmitJobRequest 提交作业请求
type SubmitJobRequest struct {
	ImageURL    string `json:"image_url,omitempty" binding:"omitempty,url"`
	ImageBase64 string `json:"image_base64,omitempty" binding:"omitempty"`
}

// Validate 验证请求
func (r *SubmitJobRequest) Validate() error {
	if r.ImageURL == "" && r.ImageBase64 == "" {
		return ErrMissingImage
	}
	return nil
}

// SubmitJobResponse 提交作业响应
type SubmitJobResponse struct {
	JobID string `json:"job_id"`
}

// JobResponse 作业查询响应
type JobResponse struct {
	ID                 string  `json:"id"`
	ImageURL           string  `json:"image_url"`
	Status             string  `json:"status"`
	TotalQuestions     int     `json:"total_questions"`
	CompletedQuestions int     `json:"completed_questions"`
	TotalScore         float64 `json:"total_score"`
	CorrectCount       int     `json:"correct_count"`
	CreatedAt          string  `json:"created_at"`
	UpdatedAt          string  `json:"updated_at"`
}

// QuestionResponse 题目响应
type QuestionResponse struct {
	ID               string   `json:"id"`
	QuestionNumber   int      `json:"question_number"`
	QuestionType     string   `json:"question_type"`
	QuestionText     string   `json:"question_text"`
	UserAnswer       string   `json:"user_answer"`
	StandardAnswer   string   `json:"standard_answer"`
	IsCorrect        *bool    `json:"is_correct"`
	Score            float64  `json:"score"`
	FullScore        float64  `json:"full_score"`
	Feedback         string   `json:"feedback"`
	Status           string   `json:"status"`
	ErrorMessage     string   `json:"error_message,omitempty"`
}

// ErrorResponse 错误响应
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

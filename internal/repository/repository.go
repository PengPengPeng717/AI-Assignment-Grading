package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"homework-correction-service/internal/config"
	"homework-correction-service/internal/models"
)

// Repository wraps database access with a connection pool.
type Repository struct {
	db *sql.DB
}

func buildDSN(cfg *config.DatabaseConfig) string {
	charset := cfg.Charset
	if charset == "" {
		charset = "utf8mb4"
	}
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=true&loc=Local",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBName, charset)
}

// NewRepository opens MySQL using cfg and configures the pool limits.
func NewRepository(cfg *config.DatabaseConfig) (*Repository, error) {
	if cfg == nil {
		return nil, fmt.Errorf("database config is nil")
	}

	db, err := sql.Open("mysql", buildDSN(cfg))
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	maxOpen := cfg.MaxOpenConns
	if maxOpen <= 0 {
		maxOpen = 25
	}
	maxIdle := cfg.MaxIdleConns
	if maxIdle <= 0 {
		maxIdle = 5
	}
	db.SetMaxOpenConns(maxOpen)
	db.SetMaxIdleConns(maxIdle)
	db.SetConnMaxLifetime(time.Hour)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return &Repository{db: db}, nil
}

// Close releases the database pool.
func (r *Repository) Close() error {
	if r == nil || r.db == nil {
		return nil
	}
	return r.db.Close()
}

// CreateJob inserts a new job row.
func (r *Repository) CreateJob(ctx context.Context, job *models.Job) error {
	if job == nil {
		return fmt.Errorf("job is nil")
	}
	const q = `INSERT INTO jobs (
		id, image_url, status, total_questions, completed_questions, total_score, correct_count, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	_, err := r.db.ExecContext(ctx, q,
		job.ID, job.ImageURL, job.Status, job.TotalQuestions, job.CompletedQuestions,
		job.TotalScore, job.CorrectCount, job.CreatedAt, job.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert job: %w", err)
	}
	return nil
}

// GetJob loads a job by id.
func (r *Repository) GetJob(ctx context.Context, jobID string) (*models.Job, error) {
	const q = `SELECT id, image_url, status, total_questions, completed_questions, total_score, correct_count, created_at, updated_at
		FROM jobs WHERE id = ?`
	row := r.db.QueryRowContext(ctx, q, jobID)
	var j models.Job
	err := row.Scan(
		&j.ID, &j.ImageURL, &j.Status, &j.TotalQuestions, &j.CompletedQuestions,
		&j.TotalScore, &j.CorrectCount, &j.CreatedAt, &j.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("job %s: %w", jobID, sql.ErrNoRows)
		}
		return nil, fmt.Errorf("get job: %w", err)
	}
	return &j, nil
}

// UpdateJobTotalQuestions sets how many questions were detected for a job.
func (r *Repository) UpdateJobTotalQuestions(ctx context.Context, jobID string, totalQuestions int) error {
	const q = `UPDATE jobs SET total_questions = ?, updated_at = ? WHERE id = ?`
	res, err := r.db.ExecContext(ctx, q, totalQuestions, time.Now().UTC(), jobID)
	if err != nil {
		return fmt.Errorf("update job total questions: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("job %s not found", jobID)
	}
	return nil
}

// UpdateJobStatus updates processing fields on a job.
func (r *Repository) UpdateJobStatus(ctx context.Context, jobID string, status string, completedQuestions int, totalScore float64) error {
	const q = `UPDATE jobs SET status = ?, completed_questions = ?, total_score = ?, updated_at = ? WHERE id = ?`
	res, err := r.db.ExecContext(ctx, q, status, completedQuestions, totalScore, time.Now().UTC(), jobID)
	if err != nil {
		return fmt.Errorf("update job status: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("job %s not found", jobID)
	}
	return nil
}

// UpdateJobComplete marks a job finished with aggregates.
func (r *Repository) UpdateJobComplete(ctx context.Context, jobID string, completedQuestions int, totalScore float64, correctCount int) error {
	const q = `UPDATE jobs SET status = ?, completed_questions = ?, total_score = ?, correct_count = ?, updated_at = ? WHERE id = ?`
	res, err := r.db.ExecContext(ctx, q, models.JobStatusCompleted, completedQuestions, totalScore, correctCount, time.Now().UTC(), jobID)
	if err != nil {
		return fmt.Errorf("update job complete: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("job %s not found", jobID)
	}
	return nil
}

// CreateQuestion inserts a question row.
func (r *Repository) CreateQuestion(ctx context.Context, question *models.Question) error {
	if question == nil {
		return fmt.Errorf("question is nil")
	}
	var isCorrect interface{}
	if question.IsCorrect != nil {
		isCorrect = *question.IsCorrect
	}
	const q = `INSERT INTO questions (
		id, job_id, question_number, question_type, subject,
		question_bbox, answer_bbox,
		question_text, user_answer, standard_answer, answer_analysis,
		question_ocr_confidence, answer_ocr_confidence,
		is_correct, score, full_score, feedback, difficulty, knowledge_points,
		status, error_message, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	_, err := r.db.ExecContext(ctx, q,
		question.ID, question.JobID, question.QuestionNumber, question.QuestionType, question.Subject,
		question.QuestionBBox, question.AnswerBBox,
		question.QuestionText, question.UserAnswer, question.StandardAnswer, question.AnswerAnalysis,
		question.QuestionOCRConfidence, question.AnswerOCRConfidence,
		isCorrect, question.Score, question.FullScore, question.Feedback, question.Difficulty, question.KnowledgePoints,
		question.Status, question.ErrorMessage, question.CreatedAt, question.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert question: %w", err)
	}
	return nil
}

// GetQuestionsByJobID returns all questions for a job ordered by question_number.
func (r *Repository) GetQuestionsByJobID(ctx context.Context, jobID string) ([]*models.Question, error) {
	const q = `SELECT id, job_id, question_number, question_type, subject,
		question_bbox, answer_bbox,
		question_text, user_answer, standard_answer, answer_analysis,
		question_ocr_confidence, answer_ocr_confidence,
		is_correct, score, full_score, feedback, difficulty, knowledge_points,
		status, error_message, created_at, updated_at
		FROM questions WHERE job_id = ? ORDER BY question_number ASC`
	rows, err := r.db.QueryContext(ctx, q, jobID)
	if err != nil {
		return nil, fmt.Errorf("query questions: %w", err)
	}
	defer rows.Close()

	var out []*models.Question
	for rows.Next() {
		var qu models.Question
		var nb sql.NullBool
		err := rows.Scan(
			&qu.ID, &qu.JobID, &qu.QuestionNumber, &qu.QuestionType, &qu.Subject,
			&qu.QuestionBBox, &qu.AnswerBBox,
			&qu.QuestionText, &qu.UserAnswer, &qu.StandardAnswer, &qu.AnswerAnalysis,
			&qu.QuestionOCRConfidence, &qu.AnswerOCRConfidence,
			&nb, &qu.Score, &qu.FullScore, &qu.Feedback, &qu.Difficulty, &qu.KnowledgePoints,
			&qu.Status, &qu.ErrorMessage, &qu.CreatedAt, &qu.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan question: %w", err)
		}
		if nb.Valid {
			v := nb.Bool
			qu.IsCorrect = &v
		}
		out = append(out, &qu)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate questions: %w", err)
	}
	return out, nil
}

// UpdateQuestionAfterPipeline persists OCR, solve, and grading outputs for a successfully processed question.
func (r *Repository) UpdateQuestionAfterPipeline(ctx context.Context, q *models.Question) error {
	if q == nil {
		return fmt.Errorf("question is nil")
	}
	var isCorrect interface{}
	if q.IsCorrect != nil {
		isCorrect = *q.IsCorrect
	}
	const sqlStmt = `UPDATE questions SET
		question_text = ?, user_answer = ?, standard_answer = ?, answer_analysis = ?,
		question_ocr_confidence = ?, answer_ocr_confidence = ?,
		is_correct = ?, score = ?, full_score = ?, feedback = ?,
		difficulty = ?, knowledge_points = ?,
		status = ?, error_message = ?, updated_at = ?
	WHERE id = ?`
	res, err := r.db.ExecContext(ctx, sqlStmt,
		q.QuestionText, q.UserAnswer, q.StandardAnswer, q.AnswerAnalysis,
		q.QuestionOCRConfidence, q.AnswerOCRConfidence,
		isCorrect, q.Score, q.FullScore, q.Feedback,
		q.Difficulty, q.KnowledgePoints,
		q.Status, q.ErrorMessage, time.Now().UTC(),
		q.ID,
	)
	if err != nil {
		return fmt.Errorf("update question after pipeline: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("question %s not found", q.ID)
	}
	return nil
}

// UpdateQuestionResult updates grading outcome for a question.
func (r *Repository) UpdateQuestionResult(ctx context.Context, questionID string, isCorrect bool, score float64, feedback string, status string) error {
	const q = `UPDATE questions SET is_correct = ?, score = ?, feedback = ?, status = ?, updated_at = ? WHERE id = ?`
	res, err := r.db.ExecContext(ctx, q, isCorrect, score, feedback, status, time.Now().UTC(), questionID)
	if err != nil {
		return fmt.Errorf("update question result: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("question %s not found", questionID)
	}
	return nil
}

// UpdateQuestionError sets error details and status on a question.
func (r *Repository) UpdateQuestionError(ctx context.Context, questionID string, errorMessage string, status string) error {
	const q = `UPDATE questions SET error_message = ?, status = ?, updated_at = ? WHERE id = ?`
	res, err := r.db.ExecContext(ctx, q, errorMessage, status, time.Now().UTC(), questionID)
	if err != nil {
		return fmt.Errorf("update question error: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("question %s not found", questionID)
	}
	return nil
}

// LogExternalCall persists an external service call audit row.
func (r *Repository) LogExternalCall(ctx context.Context, call *models.ExternalCall) error {
	if call == nil {
		return fmt.Errorf("external call is nil")
	}
	var qID interface{}
	if call.QuestionID != nil {
		qID = *call.QuestionID
	}
	const q = `INSERT INTO external_calls (
		job_id, question_id, service_name, request_payload, response_payload, duration_ms, is_success, error_message, retry_count, created_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	_, err := r.db.ExecContext(ctx, q,
		call.JobID, qID, call.ServiceName, call.RequestPayload, call.ResponsePayload,
		call.DurationMs, call.IsSuccess, call.ErrorMessage, call.RetryCount, call.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert external call: %w", err)
	}
	return nil
}

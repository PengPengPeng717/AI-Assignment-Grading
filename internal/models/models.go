package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

// BBox 边界框坐标
type BBox struct {
	X1 float64 `json:"x1"`
	Y1 float64 `json:"y1"`
	X2 float64 `json:"x2"`
	Y2 float64 `json:"y2"`
}

func (b BBox) Value() (driver.Value, error) {
	return json.Marshal(b)
}

func (b *BBox) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, b)
}

type StringArray []string

func (a StringArray) Value() (driver.Value, error) {
	return json.Marshal(a)
}

func (a *StringArray) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, a)
}

type Job struct {
	ID                 string    `json:"id" db:"id"`
	ImageURL           string    `json:"image_url" db:"image_url"`
	Status             string    `json:"status" db:"status"`
	TotalQuestions     int       `json:"total_questions" db:"total_questions"`
	CompletedQuestions int       `json:"completed_questions" db:"completed_questions"`
	TotalScore         float64   `json:"total_score" db:"total_score"`
	CorrectCount       int       `json:"correct_count" db:"correct_count"`
	CreatedAt          time.Time `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time `json:"updated_at" db:"updated_at"`
}

type Question struct {
	ID                    string       `json:"id" db:"id"`
	JobID                 string       `json:"job_id" db:"job_id"`
	QuestionNumber        int          `json:"question_number" db:"question_number"`
	QuestionType          string       `json:"question_type" db:"question_type"`
	Subject               string       `json:"subject" db:"subject"`
	QuestionBBox          BBox         `json:"question_bbox" db:"question_bbox"`
	AnswerBBox            BBox         `json:"answer_bbox" db:"answer_bbox"`
	QuestionText          string       `json:"question_text" db:"question_text"`
	UserAnswer            string       `json:"user_answer" db:"user_answer"`
	StandardAnswer        string       `json:"standard_answer" db:"standard_answer"`
	AnswerAnalysis        string       `json:"answer_analysis" db:"answer_analysis"`
	QuestionOCRConfidence float64      `json:"question_ocr_confidence" db:"question_ocr_confidence"`
	AnswerOCRConfidence   float64      `json:"answer_ocr_confidence" db:"answer_ocr_confidence"`
	IsCorrect             *bool        `json:"is_correct" db:"is_correct"`
	Score                 float64      `json:"score" db:"score"`
	FullScore             float64      `json:"full_score" db:"full_score"`
	Feedback              string       `json:"feedback" db:"feedback"`
	Difficulty            string       `json:"difficulty" db:"difficulty"`
	KnowledgePoints       StringArray  `json:"knowledge_points" db:"knowledge_points"`
	Status                string       `json:"status" db:"status"`
	ErrorMessage          string       `json:"error_message" db:"error_message"`
	CreatedAt             time.Time    `json:"created_at" db:"created_at"`
	UpdatedAt             time.Time    `json:"updated_at" db:"updated_at"`
}

type ExternalCall struct {
	ID              int             `json:"id" db:"id"`
	JobID           string          `json:"job_id" db:"job_id"`
	QuestionID      *string         `json:"question_id" db:"question_id"`
	ServiceName     string          `json:"service_name" db:"service_name"`
	RequestPayload  json.RawMessage `json:"request_payload" db:"request_payload"`
	ResponsePayload json.RawMessage `json:"response_payload" db:"response_payload"`
	DurationMs      int             `json:"duration_ms" db:"duration_ms"`
	IsSuccess       bool            `json:"is_success" db:"is_success"`
	ErrorMessage    string          `json:"error_message" db:"error_message"`
	RetryCount      int             `json:"retry_count" db:"retry_count"`
	CreatedAt       time.Time       `json:"created_at" db:"created_at"`
}

// 常量定义
const (
	JobStatusProcessing = "processing"
	JobStatusCompleted  = "completed"
	JobStatusFailed     = "failed"
)

const (
	QuestionStatusProcessing = "processing"
	QuestionStatusCompleted  = "completed"
	QuestionStatusFailed     = "failed"
)

const (
	QuestionTypeChoice      = "choice"
	QuestionTypeFill        = "fill"
	QuestionTypeShortAnswer = "short_answer"
	QuestionTypeEssay       = "essay"
)

const (
	SubjectMath      = "math"
	SubjectChinese   = "chinese"
	SubjectEnglish   = "english"
	SubjectPhysics   = "physics"
	SubjectChemistry = "chemistry"
	SubjectBiology   = "biology"
)

const (
	ServiceLayout = "layout"
	ServiceOCR    = "ocr"
	ServiceSolve  = "solve"
	ServiceGrade  = "grade"
)

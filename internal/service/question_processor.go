package service

import (
	"context"
	"fmt"

	"homework-correction-service/internal/client"
	"homework-correction-service/internal/models"
	"homework-correction-service/internal/repository"
)

// QuestionProcessor runs OCR → 解题 → 批改 for a single question.
type QuestionProcessor struct {
	OCR   *client.OCRClient
	Solve *client.SolveClient
	Grade *client.GradeClient
	Repo  *repository.Repository
}

// Process loads text from the job image (using question bboxes), solves, grades, and persists the outcome.
// External QPS is enforced inside each client. On any step failure the question is marked failed in DB
// and no error is returned unless persisting the failure state fails or ctx is cancelled.
func (p *QuestionProcessor) Process(ctx context.Context, job *models.Job, question *models.Question) error {
	if p == nil || question == nil {
		return fmt.Errorf("question processor or question is nil")
	}
	if job == nil || job.ImageURL == "" {
		return p.fail(ctx, question, "job image_url is empty")
	}
	imageURL := job.ImageURL

	qOCR, err := p.OCR.Recognize(ctx, imageURL, &question.QuestionBBox)
	if err != nil {
		return p.fail(ctx, question, fmt.Sprintf("question OCR: %v", err))
	}
	question.QuestionText = qOCR.Result.Text
	question.QuestionOCRConfidence = qOCR.Result.Confidence

	aOCR, err := p.OCR.Recognize(ctx, imageURL, &question.AnswerBBox)
	if err != nil {
		return p.fail(ctx, question, fmt.Sprintf("answer OCR: %v", err))
	}
	question.UserAnswer = aOCR.Result.Text
	question.AnswerOCRConfidence = aOCR.Result.Confidence

	solveResp, err := p.Solve.Solve(ctx, question.QuestionText, question.Subject, question.QuestionType)
	if err != nil {
		return p.fail(ctx, question, fmt.Sprintf("solve: %v", err))
	}
	question.StandardAnswer = solveResp.StandardAnswer
	question.AnswerAnalysis = solveResp.AnswerAnalysis
	question.Difficulty = solveResp.Difficulty
	question.KnowledgePoints = models.StringArray(solveResp.KnowledgePoints)

	gradeType := question.QuestionType
	if gradeType == "" {
		gradeType = models.QuestionTypeChoice
	}
	gradeResp, err := p.Grade.Grade(ctx, question.UserAnswer, question.StandardAnswer, gradeType, question.FullScore)
	if err != nil {
		return p.fail(ctx, question, fmt.Sprintf("grade: %v", err))
	}
	ok := gradeResp.IsCorrect
	question.IsCorrect = &ok
	question.Score = gradeResp.Score
	question.FullScore = gradeResp.FullScore
	question.Feedback = gradeResp.Feedback
	question.Status = models.QuestionStatusCompleted
	question.ErrorMessage = ""

	if err := p.Repo.UpdateQuestionAfterPipeline(ctx, question); err != nil {
		return err
	}
	return nil
}

func (p *QuestionProcessor) fail(ctx context.Context, question *models.Question, msg string) error {
	question.ErrorMessage = msg
	question.Status = models.QuestionStatusFailed
	if err := p.Repo.UpdateQuestionError(ctx, question.ID, msg, models.QuestionStatusFailed); err != nil {
		return err
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return nil
}

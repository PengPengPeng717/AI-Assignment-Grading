package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"homework-correction-service/internal/client"
	"homework-correction-service/internal/models"
	"homework-correction-service/internal/repository"
)

const maxConcurrentQuestions = 8

// JobProcessor runs layout detection, persists questions, and processes them in parallel.
type JobProcessor struct {
	Repo     *repository.Repository
	Layout   *client.LayoutClient
	Question *QuestionProcessor
}

// ProcessJob loads the job, detects regions, creates question rows, processes each question concurrently, then aggregates.
func (p *JobProcessor) ProcessJob(ctx context.Context, jobID string) error {
	if p == nil || p.Repo == nil || p.Layout == nil || p.Question == nil {
		return fmt.Errorf("job processor: incomplete dependencies")
	}

	job, err := p.Repo.GetJob(ctx, jobID)
	if err != nil {
		return err
	}

	layoutResp, err := p.Layout.DetectRegions(ctx, job.ImageURL)
	if err != nil {
		_ = p.Repo.UpdateJobStatus(ctx, jobID, models.JobStatusFailed, 0, 0)
		return fmt.Errorf("layout detect: %w", err)
	}

	pairs := pairQuestionAnswerRegions(layoutResp.Regions)
	if len(pairs) == 0 {
		_ = p.Repo.UpdateJobStatus(ctx, jobID, models.JobStatusFailed, 0, 0)
		return fmt.Errorf("no question/answer region pairs from layout")
	}

	now := time.Now().UTC()

	subject := strings.TrimSpace(layoutResp.Subject)
	qTypeDefault := strings.TrimSpace(layoutResp.QuestionType)

	var created []*models.Question
	for i, pair := range pairs {
		qid := uuid.NewString()
		q := &models.Question{
			ID:             qid,
			JobID:          jobID,
			QuestionNumber: i + 1,
			QuestionType:   firstNonEmpty(strings.TrimSpace(pair.Q.QuestionType), qTypeDefault, models.QuestionTypeChoice),
			Subject:        firstNonEmpty(subject, models.SubjectMath),
			QuestionBBox:     toModelBBox(pair.Q.BBox),
			AnswerBBox:       toModelBBox(pair.A.BBox),
			FullScore:        1.0,
			Status:           models.QuestionStatusProcessing,
			CreatedAt:        now,
			UpdatedAt:        now,
		}
		if err := p.Repo.CreateQuestion(ctx, q); err != nil {
			return fmt.Errorf("create question: %w", err)
		}
		created = append(created, q)
	}

	if err := p.Repo.UpdateJobTotalQuestions(ctx, jobID, len(created)); err != nil {
		return fmt.Errorf("update job total questions: %w", err)
	}

	var wg sync.WaitGroup
	conc := maxConcurrentQuestions
	if len(created) < conc {
		conc = len(created)
	}
	sem := make(chan struct{}, conc)

	for _, qu := range created {
		wg.Add(1)
		sem <- struct{}{}
		go func(qu *models.Question) {
			defer wg.Done()
			defer func() { <-sem }()
			defer func() {
				if r := recover(); r != nil {
					msg := fmt.Sprintf("panic: %v", r)
					qu.ErrorMessage = msg
					qu.Status = models.QuestionStatusFailed
					_ = p.Repo.UpdateQuestionError(ctx, qu.ID, msg, models.QuestionStatusFailed)
				}
			}()
			_ = p.Question.Process(ctx, job.ImageURL, qu)
		}(qu)
	}
	wg.Wait()

	questions, err := p.Repo.GetQuestionsByJobID(ctx, jobID)
	if err != nil {
		return fmt.Errorf("reload questions: %w", err)
	}

	var completedQuestions int
	var totalScore float64
	var correctCount int
	for _, qu := range questions {
		if qu.Status == models.QuestionStatusCompleted {
			completedQuestions++
			totalScore += qu.Score
			if qu.IsCorrect != nil && *qu.IsCorrect {
				correctCount++
			}
		}
	}

	return p.Repo.UpdateJobComplete(ctx, jobID, completedQuestions, totalScore, correctCount)
}

func toModelBBox(b client.BBox) models.BBox {
	return models.BBox{X1: b.X1, Y1: b.Y1, X2: b.X2, Y2: b.Y2}
}

func bboxLess(a, b client.BBox) bool {
	cy := (a.Y1 + a.Y2) / 2
	dy := (b.Y1 + b.Y2) / 2
	if cy != dy {
		return cy < dy
	}
	cx := (a.X1 + a.X2) / 2
	dx := (b.X1 + b.X2) / 2
	return cx < dx
}

type qaPair struct {
	Q client.LayoutRegion
	A client.LayoutRegion
}

const (
	layoutRegionUnknown = iota
	layoutRegionQuestion
	layoutRegionAnswer
)

func classifyLayoutRegion(regionType string) int {
	s := strings.ToLower(strings.TrimSpace(regionType))
	if s == "" {
		return layoutRegionUnknown
	}
	if strings.Contains(s, "answer") || strings.Contains(s, "作答") || strings.Contains(s, "手写") {
		return layoutRegionAnswer
	}
	if strings.Contains(s, "question") || strings.Contains(s, "题目") || strings.Contains(s, "stem") || strings.Contains(s, "题干") {
		return layoutRegionQuestion
	}
	return layoutRegionUnknown
}

func pairQuestionAnswerRegions(regions []client.LayoutRegion) []qaPair {
	var qs, as []client.LayoutRegion
	for _, r := range regions {
		switch classifyLayoutRegion(r.RegionType) {
		case layoutRegionAnswer:
			as = append(as, r)
		case layoutRegionQuestion:
			qs = append(qs, r)
		default:
		}
	}

	if len(qs) > 0 && len(as) > 0 {
		sort.Slice(qs, func(i, j int) bool { return bboxLess(qs[i].BBox, qs[j].BBox) })
		sort.Slice(as, func(i, j int) bool { return bboxLess(as[i].BBox, as[j].BBox) })
		n := len(qs)
		if len(as) < n {
			n = len(as)
		}
		out := make([]qaPair, 0, n)
		for i := 0; i < n; i++ {
			out = append(out, qaPair{Q: qs[i], A: as[i]})
		}
		return out
	}

	// Fallback: reading order, consecutive pairs as question + answer regions
	sorted := append([]client.LayoutRegion(nil), regions...)
	sort.Slice(sorted, func(i, j int) bool { return bboxLess(sorted[i].BBox, sorted[j].BBox) })
	var out []qaPair
	for i := 0; i+1 < len(sorted); i += 2 {
		out = append(out, qaPair{Q: sorted[i], A: sorted[i+1]})
	}
	return out
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

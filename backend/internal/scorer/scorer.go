package scorer

import (
	"fmt"
	"sort"
	"strings"

	"github.com/durgakar/application-maturity-assessment/backend/internal/analyzer"
	"github.com/durgakar/application-maturity-assessment/backend/internal/models"
)

type categoryDef struct {
	name  string
	check func(*analyzer.PageContext) analyzer.CheckResult
}

var categories = []categoryDef{
	{"Security", analyzer.AnalyzeSecurityExported},
	{"Performance", analyzer.AnalyzePerformanceExported},
	{"Reliability", analyzer.AnalyzeReliabilityExported},
	{"Accessibility", analyzer.AnalyzeAccessibilityExported},
	{"SEO & Modern", analyzer.AnalyzeSEOAndModernExported},
}

func ScoreLevel(score int) models.MaturityLevel {
	switch {
	case score >= 70:
		return models.LevelGood
	case score >= 40:
		return models.LevelBad
	default:
		return models.LevelUgly
	}
}

func BuildPipeline(category string, score int, findings []models.Finding) []models.PipelineStage {
	current := ScoreLevel(score)
	stages := []models.PipelineStage{
		{
			Level: models.LevelUgly,
			Label: "Ugly",
			Requirements: []string{
				"Application reachable over HTTP",
				"Basic HTML response",
				"Minimal security posture",
			},
		},
		{
			Level: models.LevelBad,
			Label: "Bad",
			Requirements: []string{
				"HTTPS enabled",
				"Core security headers present",
				"Acceptable response times",
				"Basic SEO and accessibility tags",
			},
		},
		{
			Level: models.LevelGood,
			Label: "Good",
			Requirements: []string{
				"Full security header suite",
				"Fast, compressed responses with caching",
				"Strong accessibility and semantic HTML",
				"Complete SEO and social metadata",
			},
		},
	}

	var uglyActions, badActions []string
	for _, f := range findings {
		if f.Level == models.LevelUgly {
			uglyActions = append(uglyActions, f.Title+": "+f.Description)
		}
		if f.Level == models.LevelBad {
			badActions = append(badActions, f.Title+": "+f.Description)
		}
	}

	for i := range stages {
		switch stages[i].Level {
		case models.LevelUgly:
			if current == models.LevelUgly {
				stages[i].Status = "current"
				stages[i].ActionsToReach = uglyActions
			} else {
				stages[i].Status = "completed"
			}
		case models.LevelBad:
			switch current {
			case models.LevelUgly:
				stages[i].Status = "upcoming"
				stages[i].ActionsToReach = append([]string{
					fmt.Sprintf("Fix all Ugly issues in %s first", category),
				}, uglyActions...)
			case models.LevelBad:
				stages[i].Status = "current"
				stages[i].ActionsToReach = badActions
			default:
				stages[i].Status = "completed"
			}
		case models.LevelGood:
			if current == models.LevelGood {
				stages[i].Status = "current"
			} else {
				stages[i].Status = "upcoming"
				stages[i].ActionsToReach = append([]string{
					fmt.Sprintf("Resolve remaining %s gaps to reach Good", category),
				}, badActions...)
			}
		}
	}

	return stages
}

func BuildRecommendations(categories []models.CategoryScore) []models.Recommendation {
	var recs []models.Recommendation
	priority := 1

	impactWeight := map[string]int{"critical": 3, "high": 2, "medium": 1, "low": 0}

	for _, cat := range categories {
		for _, f := range cat.Findings {
			if f.Level == models.LevelGood {
				continue
			}
			toLevel := models.LevelBad
			if f.Level == models.LevelBad {
				toLevel = models.LevelGood
			}
			effort := "medium"
			if f.Impact == "critical" || f.Impact == "high" {
				effort = "low"
			}
			recs = append(recs, models.Recommendation{
				Priority:    priority,
				Title:       f.Title,
				Description: f.Description,
				Category:    cat.Category,
				Effort:      effort,
				Impact:      f.Impact,
				FromLevel:   f.Level,
				ToLevel:     toLevel,
			})
			priority++
		}
	}

	sort.Slice(recs, func(i, j int) bool {
		wi := impactWeight[recs[i].Impact]
		wj := impactWeight[recs[j].Impact]
		if wi != wj {
			return wi > wj
		}
		return recs[i].Priority < recs[j].Priority
	})

	for i := range recs {
		recs[i].Priority = i + 1
	}

	if len(recs) > 12 {
		recs = recs[:12]
	}
	return recs
}

func Analyze(ctx *analyzer.PageContext) *models.AnalysisResult {
	var catScores []models.CategoryScore
	var good, bad, ugly []models.Finding
	totalScore := 0

	for _, def := range categories {
		result := def.check(ctx)
		level := ScoreLevel(result.Score)
		pipeline := BuildPipeline(def.name, result.Score, result.Findings)

		catScores = append(catScores, models.CategoryScore{
			Category: def.name,
			Score:    result.Score,
			Level:    level,
			MaxScore: result.MaxScore,
			Pipeline: pipeline,
			Findings: result.Findings,
		})
		totalScore += result.Score

		for _, f := range result.Findings {
			switch f.Level {
			case models.LevelGood:
				good = append(good, f)
			case models.LevelBad:
				bad = append(bad, f)
			case models.LevelUgly:
				ugly = append(ugly, f)
			}
		}
	}

	overall := totalScore / len(categories)
	overallLevel := ScoreLevel(overall)
	recs := BuildRecommendations(catScores)

	summary := buildSummary(overall, overallLevel, len(good), len(bad), len(ugly))

	return &models.AnalysisResult{
		URL:             ctx.URL,
		FinalURL:        ctx.FinalURL,
		OverallScore:    overall,
		OverallLevel:    overallLevel,
		ResponseTimeMs:  ctx.ResponseTime.Milliseconds(),
		StatusCode:      ctx.StatusCode,
		Categories:      catScores,
		Good:            good,
		Bad:             bad,
		Ugly:            ugly,
		Recommendations: recs,
		Summary:         summary,
	}
}

func buildSummary(score int, level models.MaturityLevel, good, bad, ugly int) string {
	levelDesc := map[models.MaturityLevel]string{
		models.LevelGood: "production-ready with strong fundamentals",
		models.LevelBad:  "functional but needs meaningful improvements",
		models.LevelUgly: "at risk — critical gaps require immediate attention",
	}
	return fmt.Sprintf(
		"Maturity score %d/100 (%s). Found %d strengths, %d moderate issues, and %d critical gaps. The application is %s.",
		score, strings.ToUpper(string(level)), good, bad, ugly, levelDesc[level],
	)
}

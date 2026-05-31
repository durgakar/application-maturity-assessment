package agent

import (
	"time"

	"github.com/durgakar/application-maturity-assessment/backend/internal/analyzer"
	"github.com/durgakar/application-maturity-assessment/backend/internal/models"
	"github.com/durgakar/application-maturity-assessment/backend/internal/scorer"
)

func AnalyzeURL(rawURL string) (*models.AnalysisResult, error) {
	ctx, err := analyzer.FetchPage(rawURL)
	if err != nil {
		return nil, err
	}

	result := scorer.Analyze(ctx)
	result.AnalyzedAt = time.Now().UTC().Format(time.RFC3339)
	return result, nil
}

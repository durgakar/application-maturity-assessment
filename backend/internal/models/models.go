package models

type MaturityLevel string

const (
	LevelUgly MaturityLevel = "ugly"
	LevelBad  MaturityLevel = "bad"
	LevelGood MaturityLevel = "good"
)

type Finding struct {
	ID          string        `json:"id"`
	Category    string        `json:"category"`
	Title       string        `json:"title"`
	Description string        `json:"description"`
	Level       MaturityLevel `json:"level"`
	Impact      string        `json:"impact"`
	Evidence    string        `json:"evidence,omitempty"`
}

type PipelineStage struct {
	Level          MaturityLevel `json:"level"`
	Label          string        `json:"label"`
	Status         string        `json:"status"`
	Requirements   []string      `json:"requirements"`
	ActionsToReach []string      `json:"actionsToReach,omitempty"`
}

type CategoryScore struct {
	Category string          `json:"category"`
	Score    int             `json:"score"`
	Level    MaturityLevel   `json:"level"`
	MaxScore int             `json:"maxScore"`
	Pipeline []PipelineStage `json:"pipeline"`
	Findings []Finding       `json:"findings"`
}

type Recommendation struct {
	Priority    int           `json:"priority"`
	Title       string        `json:"title"`
	Description string        `json:"description"`
	Category    string        `json:"category"`
	Effort      string        `json:"effort"`
	Impact      string        `json:"impact"`
	FromLevel   MaturityLevel `json:"fromLevel"`
	ToLevel     MaturityLevel `json:"toLevel"`
}

type AnalysisResult struct {
	URL             string           `json:"url"`
	FinalURL        string           `json:"finalUrl"`
	AnalyzedAt      string           `json:"analyzedAt"`
	OverallScore    int              `json:"overallScore"`
	OverallLevel    MaturityLevel    `json:"overallLevel"`
	ResponseTimeMs  int64            `json:"responseTimeMs"`
	StatusCode      int              `json:"statusCode"`
	Categories      []CategoryScore  `json:"categories"`
	Good            []Finding        `json:"good"`
	Bad             []Finding        `json:"bad"`
	Ugly            []Finding        `json:"ugly"`
	Recommendations []Recommendation `json:"recommendations"`
	Summary         string           `json:"summary"`
}

type AnalyzeRequest struct {
	URL string `json:"url"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

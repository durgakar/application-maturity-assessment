package analyzer

// Exported wrappers for scorer package access.

func AnalyzeSecurityExported(ctx *PageContext) CheckResult       { return analyzeSecurity(ctx) }
func AnalyzePerformanceExported(ctx *PageContext) CheckResult      { return analyzePerformance(ctx) }
func AnalyzeReliabilityExported(ctx *PageContext) CheckResult      { return analyzeReliability(ctx) }
func AnalyzeAccessibilityExported(ctx *PageContext) CheckResult  { return analyzeAccessibility(ctx) }
func AnalyzeSEOAndModernExported(ctx *PageContext) CheckResult   { return analyzeSEOAndModern(ctx) }

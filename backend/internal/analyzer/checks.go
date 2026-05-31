package analyzer

import (
	"fmt"
	"strings"

	"github.com/durgakar/application-maturity-assessment/backend/internal/models"
)

type CheckResult struct {
	Score    int
	MaxScore int
	Findings []models.Finding
}

func analyzeSecurity(ctx *PageContext) CheckResult {
	max := 100
	score := 0
	var findings []models.Finding
	h := normalizeHeaders(ctx.Headers)

	if ctx.HasHTTPS {
		score += 25
		findings = append(findings, models.Finding{
			ID: "sec-https", Category: "Security", Title: "HTTPS enabled",
			Description: "Application is served over a secure connection.",
			Level: models.LevelGood, Impact: "high",
		})
	} else {
		findings = append(findings, models.Finding{
			ID: "sec-no-https", Category: "Security", Title: "No HTTPS",
			Description: "Traffic is unencrypted. Users and credentials are exposed to interception.",
			Level: models.LevelUgly, Impact: "critical",
			Evidence: fmt.Sprintf("Final URL: %s", ctx.FinalURL),
		})
	}

	securityHeaders := []struct {
		key    string
		points int
		title  string
		desc   string
		ugly   bool
	}{
		{"strict-transport-security", 15, "HSTS configured", "Forces browsers to use HTTPS.", true},
		{"content-security-policy", 15, "CSP configured", "Mitigates XSS and injection attacks.", true},
		{"x-frame-options", 10, "Clickjacking protection", "Prevents embedding in malicious iframes.", false},
		{"x-content-type-options", 10, "MIME sniffing blocked", "Prevents content-type confusion attacks.", false},
		{"referrer-policy", 10, "Referrer policy set", "Controls leakage of referrer data.", false},
		{"permissions-policy", 10, "Permissions policy set", "Restricts browser feature access.", false},
	}

	for _, sh := range securityHeaders {
		if headerPresent(h, sh.key) {
			score += sh.points
			findings = append(findings, models.Finding{
				ID: "sec-" + sh.key, Category: "Security", Title: sh.title,
				Description: sh.desc, Level: models.LevelGood, Impact: "medium",
				Evidence: h[sh.key],
			})
		} else {
			level := models.LevelBad
			if sh.ugly {
				level = models.LevelUgly
			}
			findings = append(findings, models.Finding{
				ID: "sec-missing-" + sh.key, Category: "Security",
				Title: "Missing " + strings.ToUpper(strings.Split(sh.key, "-")[0]) + " header",
				Description: "Add the " + sh.key + " response header.",
				Level: level, Impact: "high",
			})
		}
	}

	if score > max {
		score = max
	}
	return CheckResult{Score: score, MaxScore: max, Findings: findings}
}

func analyzePerformance(ctx *PageContext) CheckResult {
	max := 100
	score := 0
	var findings []models.Finding
	ms := ctx.ResponseTime.Milliseconds()

	switch {
	case ms < 300:
		score += 35
		findings = append(findings, models.Finding{
			ID: "perf-fast", Category: "Performance", Title: "Fast response time",
			Description: fmt.Sprintf("Server responded in %dms.", ms),
			Level: models.LevelGood, Impact: "high", Evidence: fmt.Sprintf("%dms", ms),
		})
	case ms < 1000:
		score += 20
		findings = append(findings, models.Finding{
			ID: "perf-ok", Category: "Performance", Title: "Acceptable response time",
			Description: fmt.Sprintf("Server responded in %dms — room for improvement.", ms),
			Level: models.LevelBad, Impact: "medium", Evidence: fmt.Sprintf("%dms", ms),
		})
	default:
		score += 5
		findings = append(findings, models.Finding{
			ID: "perf-slow", Category: "Performance", Title: "Slow response time",
			Description: fmt.Sprintf("Server took %dms — users will notice delays.", ms),
			Level: models.LevelUgly, Impact: "high", Evidence: fmt.Sprintf("%dms", ms),
		})
	}

	if ctx.UsesCompression {
		score += 25
		findings = append(findings, models.Finding{
			ID: "perf-compress", Category: "Performance", Title: "Compression enabled",
			Description: "Responses use gzip/brotli compression.",
			Level: models.LevelGood, Impact: "medium",
		})
	} else {
		findings = append(findings, models.Finding{
			ID: "perf-no-compress", Category: "Performance", Title: "No compression",
			Description: "Enable gzip or brotli to reduce payload size.",
			Level: models.LevelBad, Impact: "medium",
		})
	}

	sizeKB := ctx.ContentLength / 1024
	switch {
	case sizeKB < 500:
		score += 25
		findings = append(findings, models.Finding{
			ID: "perf-size-ok", Category: "Performance", Title: "Lean page size",
			Description: fmt.Sprintf("HTML payload is ~%dKB.", sizeKB),
			Level: models.LevelGood, Impact: "medium",
		})
	case sizeKB < 1500:
		score += 15
		findings = append(findings, models.Finding{
			ID: "perf-size-mid", Category: "Performance", Title: "Moderate page size",
			Description: fmt.Sprintf("HTML payload is ~%dKB.", sizeKB),
			Level: models.LevelBad, Impact: "medium",
		})
	default:
		score += 5
		findings = append(findings, models.Finding{
			ID: "perf-size-large", Category: "Performance", Title: "Heavy page size",
			Description: fmt.Sprintf("HTML payload is ~%dKB.", sizeKB),
			Level: models.LevelUgly, Impact: "high",
		})
	}

	h := normalizeHeaders(ctx.Headers)
	if headerPresent(h, "cache-control") {
		score += 15
		findings = append(findings, models.Finding{
			ID: "perf-cache", Category: "Performance", Title: "Cache headers present",
			Description: "Static assets can be cached by browsers/CDNs.",
			Level: models.LevelGood, Impact: "medium", Evidence: h["cache-control"],
		})
	} else {
		findings = append(findings, models.Finding{
			ID: "perf-no-cache", Category: "Performance", Title: "No cache headers",
			Description: "Add Cache-Control headers for static resources.",
			Level: models.LevelBad, Impact: "medium",
		})
	}

	if score > max {
		score = max
	}
	return CheckResult{Score: score, MaxScore: max, Findings: findings}
}

func analyzeReliability(ctx *PageContext) CheckResult {
	max := 100
	score := 0
	var findings []models.Finding

	switch {
	case ctx.StatusCode >= 200 && ctx.StatusCode < 300:
		score += 40
		findings = append(findings, models.Finding{
			ID: "rel-200", Category: "Reliability", Title: "Healthy HTTP status",
			Description: fmt.Sprintf("Returned %d OK.", ctx.StatusCode),
			Level: models.LevelGood, Impact: "critical",
		})
	case ctx.StatusCode >= 300 && ctx.StatusCode < 400:
		score += 25
		findings = append(findings, models.Finding{
			ID: "rel-redirect", Category: "Reliability", Title: "Redirect response",
			Description: fmt.Sprintf("Returned %d — verify redirect chain.", ctx.StatusCode),
			Level: models.LevelBad, Impact: "medium",
		})
	case ctx.StatusCode >= 400 && ctx.StatusCode < 500:
		score += 10
		findings = append(findings, models.Finding{
			ID: "rel-4xx", Category: "Reliability", Title: "Client error response",
			Description: fmt.Sprintf("Returned %d — page may be broken.", ctx.StatusCode),
			Level: models.LevelUgly, Impact: "critical",
		})
	default:
		findings = append(findings, models.Finding{
			ID: "rel-5xx", Category: "Reliability", Title: "Server error",
			Description: fmt.Sprintf("Returned %d — application is failing.", ctx.StatusCode),
			Level: models.LevelUgly, Impact: "critical",
		})
	}

	if ctx.URL != ctx.FinalURL {
		score += 15
		findings = append(findings, models.Finding{
			ID: "rel-redirect-chain", Category: "Reliability", Title: "URL redirects",
			Description: "Application redirects to a canonical URL.",
			Level: models.LevelGood, Impact: "low", Evidence: ctx.FinalURL,
		})
	} else {
		score += 10
	}

	if ctx.Document != nil {
		score += 30
		findings = append(findings, models.Finding{
			ID: "rel-valid-html", Category: "Reliability", Title: "Valid HTML document",
			Description: "Response parsed as well-formed HTML.",
			Level: models.LevelGood, Impact: "medium",
		})
	} else {
		findings = append(findings, models.Finding{
			ID: "rel-no-html", Category: "Reliability", Title: "Non-HTML response",
			Description: "Could not parse HTML — may be API-only or malformed.",
			Level: models.LevelBad, Impact: "medium",
		})
		score += 10
	}

	h := normalizeHeaders(ctx.Headers)
	if headerPresent(h, "content-type") {
		score += 15
		findings = append(findings, models.Finding{
			ID: "rel-content-type", Category: "Reliability", Title: "Content-Type declared",
			Description: "Response declares its media type.",
			Level: models.LevelGood, Impact: "low", Evidence: h["content-type"],
		})
	} else {
		findings = append(findings, models.Finding{
			ID: "rel-no-content-type", Category: "Reliability", Title: "Missing Content-Type",
			Description: "Always set Content-Type on responses.",
			Level: models.LevelBad, Impact: "low",
		})
	}

	if score > max {
		score = max
	}
	return CheckResult{Score: score, MaxScore: max, Findings: findings}
}

func analyzeAccessibility(ctx *PageContext) CheckResult {
	max := 100
	score := 0
	var findings []models.Finding

	if ctx.Document == nil {
		return CheckResult{
			Score: 0, MaxScore: max,
			Findings: []models.Finding{{
				ID: "a11y-no-doc", Category: "Accessibility", Title: "Cannot assess accessibility",
				Description: "No HTML document available for analysis.",
				Level: models.LevelUgly, Impact: "high",
			}},
		}
	}

	if hasLangAttr(ctx.Document) {
		score += 20
		findings = append(findings, models.Finding{
			ID: "a11y-lang", Category: "Accessibility", Title: "Language attribute set",
			Description: "html lang attribute helps screen readers.",
			Level: models.LevelGood, Impact: "medium",
		})
	} else {
		findings = append(findings, models.Finding{
			ID: "a11y-no-lang", Category: "Accessibility", Title: "Missing lang attribute",
			Description: "Add lang=\"en\" to the html element.",
			Level: models.LevelUgly, Impact: "medium",
		})
	}

	if hasViewportMeta(ctx.Document) {
		score += 20
		findings = append(findings, models.Finding{
			ID: "a11y-viewport", Category: "Accessibility", Title: "Viewport meta tag present",
			Description: "Page is configured for mobile/responsive display.",
			Level: models.LevelGood, Impact: "high",
		})
	} else {
		findings = append(findings, models.Finding{
			ID: "a11y-no-viewport", Category: "Accessibility", Title: "Missing viewport meta",
			Description: "Add viewport meta for responsive layout.",
			Level: models.LevelUgly, Impact: "high",
		})
	}

	total, missing := countImagesWithoutAlt(ctx.Document)
	switch {
	case total == 0:
		score += 20
	case missing == 0:
		score += 30
		findings = append(findings, models.Finding{
			ID: "a11y-alt-ok", Category: "Accessibility", Title: "All images have alt text",
			Description: fmt.Sprintf("Checked %d images.", total),
			Level: models.LevelGood, Impact: "medium",
		})
	default:
		level := models.LevelBad
		if float64(total-missing)/float64(total) < 0.5 {
			level = models.LevelUgly
			score += 5
		} else {
			score += 15
		}
		findings = append(findings, models.Finding{
			ID: "a11y-alt-missing", Category: "Accessibility", Title: "Images missing alt text",
			Description: fmt.Sprintf("%d of %d images lack alt attributes.", missing, total),
			Level: level, Impact: "high",
		})
	}

	headings := countTags(ctx.Document, "h1")
	switch {
	case headings == 1:
		score += 20
		findings = append(findings, models.Finding{
			ID: "a11y-h1", Category: "Accessibility", Title: "Single H1 heading",
			Description: "Page has one primary heading.",
			Level: models.LevelGood, Impact: "medium",
		})
	case headings == 0:
		findings = append(findings, models.Finding{
			ID: "a11y-no-h1", Category: "Accessibility", Title: "No H1 heading",
			Description: "Add a single H1 to describe main content.",
			Level: models.LevelBad, Impact: "medium",
		})
	default:
		score += 10
		findings = append(findings, models.Finding{
			ID: "a11y-multi-h1", Category: "Accessibility", Title: "Multiple H1 headings",
			Description: fmt.Sprintf("Found %d H1 tags.", headings),
			Level: models.LevelBad, Impact: "low",
		})
	}

	semanticTags := countTags(ctx.Document, "main") + countTags(ctx.Document, "nav") + countTags(ctx.Document, "header")
	if semanticTags >= 2 {
		score += 10
		findings = append(findings, models.Finding{
			ID: "a11y-semantic", Category: "Accessibility", Title: "Semantic HTML landmarks",
			Description: "Uses main/nav/header elements.",
			Level: models.LevelGood, Impact: "medium",
		})
	} else {
		findings = append(findings, models.Finding{
			ID: "a11y-no-semantic", Category: "Accessibility", Title: "Limited semantic HTML",
			Description: "Use semantic elements for accessibility.",
			Level: models.LevelBad, Impact: "medium",
		})
	}

	if score > max {
		score = max
	}
	return CheckResult{Score: score, MaxScore: max, Findings: findings}
}

func analyzeSEOAndModern(ctx *PageContext) CheckResult {
	max := 100
	score := 0
	var findings []models.Finding

	if ctx.Document == nil {
		return CheckResult{Score: 10, MaxScore: max, Findings: findings}
	}

	title := findTitle(ctx.Document)
	switch {
	case len(title) >= 10 && len(title) <= 70:
		score += 25
		findings = append(findings, models.Finding{
			ID: "seo-title", Category: "SEO & Modern", Title: "Good page title",
			Description: fmt.Sprintf("Title: \"%s\"", title),
			Level: models.LevelGood, Impact: "high", Evidence: title,
		})
	case title != "":
		score += 12
		findings = append(findings, models.Finding{
			ID: "seo-title-weak", Category: "SEO & Modern", Title: "Suboptimal page title",
			Description: fmt.Sprintf("Title length is %d chars.", len(title)),
			Level: models.LevelBad, Impact: "medium", Evidence: title,
		})
	default:
		findings = append(findings, models.Finding{
			ID: "seo-no-title", Category: "SEO & Modern", Title: "Missing page title",
			Description: "Add a descriptive <title> tag.",
			Level: models.LevelUgly, Impact: "high",
		})
	}

	desc := findMeta(ctx.Document, "description")
	switch {
	case len(desc) >= 50 && len(desc) <= 160:
		score += 25
		findings = append(findings, models.Finding{
			ID: "seo-desc", Category: "SEO & Modern", Title: "Meta description present",
			Description: "Page has a well-sized meta description.",
			Level: models.LevelGood, Impact: "high",
		})
	case desc != "":
		score += 12
		findings = append(findings, models.Finding{
			ID: "seo-desc-weak", Category: "SEO & Modern", Title: "Weak meta description",
			Description: "Meta description should be 50-160 characters.",
			Level: models.LevelBad, Impact: "medium",
		})
	default:
		findings = append(findings, models.Finding{
			ID: "seo-no-desc", Category: "SEO & Modern", Title: "Missing meta description",
			Description: "Add meta name=\"description\" for search snippets.",
			Level: models.LevelBad, Impact: "medium",
		})
	}

	if findMeta(ctx.Document, "og:title") != "" {
		score += 15
		findings = append(findings, models.Finding{
			ID: "seo-og", Category: "SEO & Modern", Title: "Open Graph tags present",
			Description: "Social sharing metadata is configured.",
			Level: models.LevelGood, Impact: "medium",
		})
	} else {
		findings = append(findings, models.Finding{
			ID: "seo-no-og", Category: "SEO & Modern", Title: "Missing Open Graph tags",
			Description: "Add og:title, og:description, og:image.",
			Level: models.LevelBad, Impact: "low",
		})
	}

	if countTags(ctx.Document, "link") > 0 {
		score += 10
		findings = append(findings, models.Finding{
			ID: "seo-favicon", Category: "SEO & Modern", Title: "Link resources declared",
			Description: "Page declares external resources.",
			Level: models.LevelGood, Impact: "low",
		})
	}

	h := normalizeHeaders(ctx.Headers)
	if strings.Contains(h["server"], "cloudflare") || strings.Contains(h["via"], "cloudfront") || headerPresent(h, "x-cache") {
		score += 15
		findings = append(findings, models.Finding{
			ID: "seo-cdn", Category: "SEO & Modern", Title: "CDN/proxy detected",
			Description: "Application appears to use edge caching or a CDN.",
			Level: models.LevelGood, Impact: "medium",
		})
	} else {
		findings = append(findings, models.Finding{
			ID: "seo-no-cdn", Category: "SEO & Modern", Title: "No CDN detected",
			Description: "Consider a CDN for global performance.",
			Level: models.LevelBad, Impact: "medium",
		})
	}

	if strings.Contains(string(ctx.Body), "rel=\"canonical\"") {
		score += 10
		findings = append(findings, models.Finding{
			ID: "seo-canonical", Category: "SEO & Modern", Title: "Canonical URL set",
			Description: "Helps search engines identify the primary page URL.",
			Level: models.LevelGood, Impact: "medium",
		})
	}

	if score > max {
		score = max
	}
	return CheckResult{Score: score, MaxScore: max, Findings: findings}
}

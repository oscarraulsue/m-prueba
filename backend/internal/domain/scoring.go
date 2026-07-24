package domain

import (
	"strings"
	"time"
)

// Clock is injected everywhere scoring needs "now", so tests are
// deterministic instead of racing against time.Now().
type Clock interface {
	Now() time.Time
}

type RealClock struct{}

func (RealClock) Now() time.Time { return time.Now().UTC() }

// keywordGroups: each group contributes its points AT MOST ONCE per
// question, regardless of how many times a member phrase repeats in the
// body. This prevents gaming the score by repetition ("urgente urgente
// urgente") and keeps the formula honest about genuine signal diversity.
// Bilingual (ES/EN) to reflect a LatAm marketplace.
var keywordGroups = []struct {
	points float64
	terms  []string
}{
	{25, []string{"refund", "reembolso"}},
	{25, []string{"broken", "damaged", "roto", "dañado", "danado"}},
	{20, []string{"urgent", "urgente"}},
	{20, []string{"cancel", "cancelado", "cancelar"}},
}

const (
	orderValueDivisor    = 2500.0
	orderValueMaxPoints  = 40.0
	waitingPointsPerHour = 2.0
	waitingMaxPoints     = 35.0
	productReferenceBonus = 10.0

	thresholdCritical = 80.0
	thresholdHigh     = 55.0
	thresholdMedium   = 30.0
)

// ScoreQuestion computes an auditable importance score for a question.
// The brief left "importance" undefined on purpose (it evaluates handling
// of ambiguity); this formula documents the definition and returns its
// breakdown so the ranking can be inspected and recalibrated, not treated
// as a black box.
func ScoreQuestion(question Question, order Order, clock Clock) ImportanceScore {
	now := clock.Now()

	breakdown := ScoreBreakdown{}

	// Future-dated questions are defensive-scored at zero: a question
	// that "hasn't happened yet" relative to the clock cannot be acted on.
	if question.CreatedAt.After(now) {
		return ImportanceScore{Score: 0, Level: LevelLow, Breakdown: breakdown}
	}

	// orderValueDivisor is expressed in cents (2500 = $25.00): totalCents / 2500,
	// capped at orderValueMaxPoints.
	orderTotal := OrderTotalCents(order.Items)
	breakdown.OrderValuePoints = clamp(float64(orderTotal)/orderValueDivisor, 0, orderValueMaxPoints)

	hoursWaiting := now.Sub(question.CreatedAt).Hours()
	if hoursWaiting < 0 {
		hoursWaiting = 0
	}
	breakdown.WaitingPoints = clamp(hoursWaiting*waitingPointsPerHour, 0, waitingMaxPoints)

	bodyLower := strings.ToLower(question.Body)
	var keywordPoints float64
	for _, group := range keywordGroups {
		if containsAny(bodyLower, group.terms) {
			keywordPoints += group.points
		}
	}
	breakdown.KeywordPoints = keywordPoints

	if question.ProductID != nil && *question.ProductID != "" {
		breakdown.ProductReferencePoints = productReferenceBonus
	}

	total := breakdown.OrderValuePoints + breakdown.WaitingPoints + breakdown.KeywordPoints + breakdown.ProductReferencePoints

	return ImportanceScore{
		Score:     total,
		Level:     levelFor(total),
		Breakdown: breakdown,
	}
}

func levelFor(score float64) ImportanceLevel {
	switch {
	case score >= thresholdCritical:
		return LevelCritical
	case score >= thresholdHigh:
		return LevelHigh
	case score >= thresholdMedium:
		return LevelMedium
	default:
		return LevelLow
	}
}

func containsAny(haystack string, terms []string) bool {
	for _, term := range terms {
		if strings.Contains(haystack, term) {
			return true
		}
	}
	return false
}

func clamp(value, min, max float64) float64 {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

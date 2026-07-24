package domain

import (
	"testing"
	"time"
)

type fixedClock struct{ t time.Time }

func (c fixedClock) Now() time.Time { return c.t }

func mustProductID(id string) *string { return &id }

func TestScoreQuestionKeywordGroupsCountOnce(t *testing.T) {
	clock := fixedClock{t: time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)}
	order := Order{
		Items: []OrderItem{{Quantity: 1, UnitPriceCents: 0}},
	}
	question := Question{
		Body:      "urgente urgente urgente, esto es urgente!!",
		CreatedAt: clock.t,
	}
	got := ScoreQuestion(question, order, clock)
	if got.Breakdown.KeywordPoints != 20 {
		t.Fatalf("expected keyword group to count once (20 pts), got %v", got.Breakdown.KeywordPoints)
	}
}

func TestScoreQuestionMultipleGroupsStack(t *testing.T) {
	clock := fixedClock{t: time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)}
	order := Order{Items: []OrderItem{{Quantity: 1, UnitPriceCents: 0}}}
	question := Question{
		Body:      "Producto llegó roto, necesito reembolso urgente",
		CreatedAt: clock.t,
	}
	got := ScoreQuestion(question, order, clock)
	// broken/roto (25) + refund/reembolso (25) + urgent/urgente (20) = 70
	if got.Breakdown.KeywordPoints != 70 {
		t.Fatalf("expected 70 keyword points from 3 distinct groups, got %v", got.Breakdown.KeywordPoints)
	}
}

func TestScoreQuestionOrderValueCapped(t *testing.T) {
	clock := fixedClock{t: time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)}
	order := Order{Items: []OrderItem{{Quantity: 1, UnitPriceCents: 999999}}}
	question := Question{CreatedAt: clock.t}
	got := ScoreQuestion(question, order, clock)
	if got.Breakdown.OrderValuePoints != orderValueMaxPoints {
		t.Fatalf("expected order value points capped at %v, got %v", orderValueMaxPoints, got.Breakdown.OrderValuePoints)
	}
}

func TestScoreQuestionWaitingPointsCapped(t *testing.T) {
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	clock := fixedClock{t: now}
	order := Order{Items: []OrderItem{{Quantity: 1, UnitPriceCents: 0}}}
	question := Question{CreatedAt: now.Add(-1000 * time.Hour)}
	got := ScoreQuestion(question, order, clock)
	if got.Breakdown.WaitingPoints != waitingMaxPoints {
		t.Fatalf("expected waiting points capped at %v, got %v", waitingMaxPoints, got.Breakdown.WaitingPoints)
	}
}

func TestScoreQuestionProductReferenceBonus(t *testing.T) {
	clock := fixedClock{t: time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)}
	order := Order{Items: []OrderItem{{Quantity: 1, UnitPriceCents: 0}}}
	withProduct := Question{CreatedAt: clock.t, ProductID: mustProductID("prod-1")}
	withoutProduct := Question{CreatedAt: clock.t}

	gotWith := ScoreQuestion(withProduct, order, clock)
	gotWithout := ScoreQuestion(withoutProduct, order, clock)

	if gotWith.Breakdown.ProductReferencePoints != 10 {
		t.Fatalf("expected 10 bonus points when referencing a product, got %v", gotWith.Breakdown.ProductReferencePoints)
	}
	if gotWithout.Breakdown.ProductReferencePoints != 0 {
		t.Fatalf("expected 0 bonus points without a product reference, got %v", gotWithout.Breakdown.ProductReferencePoints)
	}
}

func TestScoreQuestionFutureDatedScoresZero(t *testing.T) {
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	clock := fixedClock{t: now}
	order := Order{Items: []OrderItem{{Quantity: 1, UnitPriceCents: 999999}}}
	question := Question{
		Body:      "urgente reembolso roto",
		CreatedAt: now.Add(24 * time.Hour),
	}
	got := ScoreQuestion(question, order, clock)
	if got.Score != 0 || got.Level != LevelLow {
		t.Fatalf("expected future-dated question to score 0/Low, got score=%v level=%v", got.Score, got.Level)
	}
}

func TestScoreQuestionLevelThresholds(t *testing.T) {
	clock := fixedClock{t: time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)}
	cases := []struct {
		name  string
		score float64
		want  ImportanceLevel
	}{
		{"exactly critical threshold", 80, LevelCritical},
		{"exactly high threshold", 55, LevelHigh},
		{"exactly medium threshold", 30, LevelMedium},
		{"below medium is low", 29.9, LevelLow},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := levelFor(tc.score); got != tc.want {
				t.Fatalf("expected %v for score %v, got %v", tc.want, tc.score, got)
			}
		})
	}
	_ = clock
}

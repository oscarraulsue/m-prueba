package domain

import "time"

type OrderStatus string

const (
	StatusPending   OrderStatus = "pending"
	StatusShipped   OrderStatus = "shipped"
	StatusDelivered OrderStatus = "delivered"
	StatusCancelled OrderStatus = "cancelled"
)

type QuestionStatus string

const (
	QuestionOpen     QuestionStatus = "open"
	QuestionResolved QuestionStatus = "resolved"
)

type ImportanceLevel string

const (
	LevelCritical ImportanceLevel = "Critical"
	LevelHigh     ImportanceLevel = "High"
	LevelMedium   ImportanceLevel = "Medium"
	LevelLow      ImportanceLevel = "Low"
)

type BuyerInfo struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type OrderItem struct {
	ProductID      string `json:"productId"`
	Name           string `json:"name"`
	Quantity       int    `json:"quantity"`
	UnitPriceCents int64  `json:"unitPriceCents"`
}

type Order struct {
	ID        string      `json:"id"`
	SellerID  string      `json:"sellerId"`
	Buyer     BuyerInfo   `json:"buyer"`
	Status    OrderStatus `json:"status"`
	CreatedAt time.Time   `json:"createdAt"`
	Items     []OrderItem `json:"items"`
}

type Reply struct {
	ID         string    `json:"id"`
	QuestionID string    `json:"questionId"`
	SellerID   string    `json:"sellerId"`
	Body       string    `json:"body"`
	CreatedAt  time.Time `json:"createdAt"`
}

type Question struct {
	ID          string         `json:"id"`
	OrderID     string         `json:"orderId"`
	SellerID    string         `json:"sellerId"`
	ProductID   *string        `json:"productId,omitempty"`
	Body        string         `json:"body"`
	Status      QuestionStatus `json:"status"`
	CreatedAt   time.Time      `json:"createdAt"`
	ResolvedAt  *time.Time     `json:"resolvedAt,omitempty"`
	Replies     []Reply        `json:"replies"`
}

type ScoreBreakdown struct {
	OrderValuePoints      float64 `json:"orderValuePoints"`
	WaitingPoints         float64 `json:"waitingPoints"`
	KeywordPoints         float64 `json:"keywordPoints"`
	ProductReferencePoints float64 `json:"productReferencePoints"`
}

type ImportanceScore struct {
	Score     float64         `json:"score"`
	Level     ImportanceLevel `json:"level"`
	Breakdown ScoreBreakdown  `json:"breakdown"`
}

// ScoredQuestionResult is the shape returned by the unresolved-questions
// ranking: the question, its parent order, and the computed importance.
type ScoredQuestionResult struct {
	Question   Question        `json:"question"`
	Order      Order           `json:"order"`
	Importance ImportanceScore `json:"importance"`
}

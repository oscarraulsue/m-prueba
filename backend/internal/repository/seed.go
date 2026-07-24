package repository

import (
	"log"
	"time"

	"github.com/hackerrank/challenge/internal/domain"
)

func stringPtr(s string) *string { return &s }
func timePtr(t time.Time) *time.Time { return &t }

// SeedDemoData populates the repository with three demo sellers spanning
// every order status, plus bilingual buyer questions (including an
// urgent-keyword example and an already-resolved thread) so filters,
// scoring, and notifications can all be exercised end to end.
func SeedDemoData(repo *MemoryRepository, now time.Time) {
	orders := []domain.Order{
		{
			ID: "ord-1001", SellerID: "seller-001",
			Buyer:     domain.BuyerInfo{ID: "buyer-1", Name: "Camila Rojas", Email: "camila.rojas@example.com"},
			Status:    domain.StatusPending,
			CreatedAt: now.Add(-72 * time.Hour),
			Items: []domain.OrderItem{
				{ProductID: "prod-101", Name: "Auriculares inalámbricos", Quantity: 1, UnitPriceCents: 8999},
			},
		},
		{
			ID: "ord-1002", SellerID: "seller-001",
			Buyer:     domain.BuyerInfo{ID: "buyer-2", Name: "Juan Pérez", Email: "juan.perez@example.com"},
			Status:    domain.StatusShipped,
			CreatedAt: now.Add(-48 * time.Hour),
			Items: []domain.OrderItem{
				{ProductID: "prod-102", Name: "Cargador rápido USB-C", Quantity: 2, UnitPriceCents: 2999},
			},
		},
		{
			ID: "ord-1003", SellerID: "seller-001",
			Buyer:     domain.BuyerInfo{ID: "buyer-3", Name: "Laura Gómez", Email: "laura.gomez@example.com"},
			Status:    domain.StatusDelivered,
			CreatedAt: now.Add(-240 * time.Hour),
			Items: []domain.OrderItem{
				{ProductID: "prod-103", Name: "Mouse ergonómico", Quantity: 1, UnitPriceCents: 4999},
			},
		},
		{
			ID: "ord-1004", SellerID: "seller-001",
			Buyer:     domain.BuyerInfo{ID: "buyer-4", Name: "Andrés Martín", Email: "andres.martin@example.com"},
			Status:    domain.StatusCancelled,
			CreatedAt: now.Add(-120 * time.Hour),
			Items: []domain.OrderItem{
				{ProductID: "prod-104", Name: "Teclado mecánico", Quantity: 1, UnitPriceCents: 15999},
			},
		},
		{
			ID: "ord-1005", SellerID: "seller-001",
			Buyer:     domain.BuyerInfo{ID: "buyer-5", Name: "Camila Rojas", Email: "camila.rojas@example.com"},
			Status:    domain.StatusPending,
			CreatedAt: now.Add(-6 * time.Hour),
			Items: []domain.OrderItem{
				{ProductID: "prod-101", Name: "Auriculares inalámbricos", Quantity: 3, UnitPriceCents: 8999},
			},
		},
		{
			ID: "ord-1006", SellerID: "seller-001",
			Buyer:     domain.BuyerInfo{ID: "buyer-6", Name: "Sofía Herrera", Email: "sofia.herrera@example.com"},
			Status:    domain.StatusShipped,
			CreatedAt: now.Add(-30 * time.Hour),
			Items: []domain.OrderItem{
				{ProductID: "prod-105", Name: "Batería externa 10000mAh", Quantity: 1, UnitPriceCents: 6499},
			},
		},
		{
			ID: "ord-1007", SellerID: "seller-001",
			Buyer:     domain.BuyerInfo{ID: "buyer-7", Name: "Diego Vargas", Email: "diego.vargas@example.com"},
			Status:    domain.StatusDelivered,
			CreatedAt: now.Add(-500 * time.Hour),
			Items: []domain.OrderItem{
				{ProductID: "prod-106", Name: "Funda protectora", Quantity: 2, UnitPriceCents: 1999},
			},
		},
		{
			ID: "ord-1008", SellerID: "seller-001",
			Buyer:     domain.BuyerInfo{ID: "buyer-8", Name: "Valentina Cruz", Email: "valentina.cruz@example.com"},
			Status:    domain.StatusPending,
			CreatedAt: now.Add(-2 * time.Hour),
			Items: []domain.OrderItem{
				{ProductID: "prod-107", Name: "Soporte para laptop", Quantity: 1, UnitPriceCents: 3499},
			},
		},
		{
			ID: "ord-2001", SellerID: "seller-002",
			Buyer:     domain.BuyerInfo{ID: "buyer-9", Name: "Mateo Silva", Email: "mateo.silva@example.com"},
			Status:    domain.StatusPending,
			CreatedAt: now.Add(-96 * time.Hour),
			Items: []domain.OrderItem{
				{ProductID: "prod-201", Name: "Monitor 27 pulgadas", Quantity: 1, UnitPriceCents: 189999},
			},
		},
		{
			ID: "ord-2002", SellerID: "seller-002",
			Buyer:     domain.BuyerInfo{ID: "buyer-10", Name: "Isabella Torres", Email: "isabella.torres@example.com"},
			Status:    domain.StatusShipped,
			CreatedAt: now.Add(-20 * time.Hour),
			Items: []domain.OrderItem{
				{ProductID: "prod-202", Name: "Webcam 1080p", Quantity: 1, UnitPriceCents: 5999},
			},
		},
		{
			ID: "ord-3001", SellerID: "seller-003",
			Buyer:     domain.BuyerInfo{ID: "buyer-11", Name: "Emilia Castro", Email: "emilia.castro@example.com"},
			Status:    domain.StatusPending,
			CreatedAt: now.Add(-10 * time.Hour),
			Items: []domain.OrderItem{
				{ProductID: "prod-301", Name: "Chaqueta de cuero", Quantity: 1, UnitPriceCents: 24999},
			},
		},
		{
			ID: "ord-3002", SellerID: "seller-003",
			Buyer:     domain.BuyerInfo{ID: "buyer-12", Name: "Nicolás Ramírez", Email: "nicolas.ramirez@example.com"},
			Status:    domain.StatusDelivered,
			CreatedAt: now.Add(-300 * time.Hour),
			Items: []domain.OrderItem{
				{ProductID: "prod-302", Name: "Zapatillas urbanas", Quantity: 1, UnitPriceCents: 17999},
			},
		},
	}

	for _, order := range orders {
		repo.SeedOrder(order)
	}

	seedQuestions := []domain.Question{
		{
			ID: "q-1001", OrderID: "ord-1001", SellerID: "seller-001",
			ProductID: stringPtr("prod-101"),
			Body:      "Hi, when will this order ship? It's been a few days.",
			Status:    domain.QuestionOpen,
			CreatedAt: now.Add(-70 * time.Hour),
			Replies:   nil,
		},
		{
			ID: "q-1002", OrderID: "ord-1002", SellerID: "seller-001",
			ProductID: stringPtr("prod-102"),
			Body:      "El cargador llegó dañado, necesito un reembolso urgente.",
			Status:    domain.QuestionOpen,
			CreatedAt: now.Add(-40 * time.Hour),
		},
		{
			ID: "q-1003", OrderID: "ord-1005", SellerID: "seller-001",
			ProductID: stringPtr("prod-101"),
			Body:      "¿Tienen disponible en color negro?",
			Status:    domain.QuestionResolved,
			CreatedAt: now.Add(-5 * time.Hour),
			ResolvedAt: timePtr(now.Add(-4 * time.Hour)),
			Replies: []domain.Reply{
				{ID: "rep-1", QuestionID: "q-1003", SellerID: "seller-001", Body: "Sí, tenemos en negro y blanco.", CreatedAt: now.Add(-4*time.Hour - 30*time.Minute)},
			},
		},
		{
			ID: "q-1004", OrderID: "ord-1006", SellerID: "seller-001",
			Body:      "This is urgent — the battery arrived broken and I want to cancel.",
			Status:    domain.QuestionOpen,
			CreatedAt: now.Add(-28 * time.Hour),
		},
		{
			ID: "q-2001", OrderID: "ord-2001", SellerID: "seller-002",
			ProductID: stringPtr("prod-201"),
			Body:      "¿El monitor incluye cable HDMI?",
			Status:    domain.QuestionOpen,
			CreatedAt: now.Add(-90 * time.Hour),
		},
		{
			ID: "q-3001", OrderID: "ord-3001", SellerID: "seller-003",
			ProductID: stringPtr("prod-301"),
			Body:      "Necesito cancelar el pedido, ¿es posible?",
			Status:    domain.QuestionOpen,
			CreatedAt: now.Add(-8 * time.Hour),
		},
	}

	for _, question := range seedQuestions {
		if err := repo.CreateQuestion(question); err != nil {
			log.Printf("seed: failed to create question %s: %v", question.ID, err)
		}
	}
}

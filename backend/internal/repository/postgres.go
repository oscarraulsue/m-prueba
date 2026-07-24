package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/hackerrank/challenge/internal/domain"
)

// PostgresRepository is an example SQL adapter satisfying the same
// OrderRepository and QuestionRepository interfaces as MemoryRepository.
// It exists to demonstrate the seam: service/ and handlers/ never import
// this file, they only import the interfaces in repository.go. Swapping
// MemoryRepository for this type in main.go is the only wiring change
// needed anywhere in the codebase.
//
// It uses database/sql directly (driver-agnostic) rather than an ORM, to
// stay consistent with the project's "standard library first" approach.
// Wire it up with any driver that registers itself with database/sql,
// e.g. github.com/jackc/pgx/v5/stdlib or github.com/lib/pq:
//
//	db, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
//	repo := repository.NewPostgresRepository(db)
type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

// --- Orders ---

func (r *PostgresRepository) ListBySeller(sellerID string, filter OrderFilter) ([]domain.Order, error) {
	query := `
		SELECT id, seller_id, buyer_id, buyer_name, buyer_email, status, created_at, items
		FROM orders
		WHERE seller_id = $1`
	args := []interface{}{sellerID}

	if filter.Status != "" {
		args = append(args, string(filter.Status))
		query += fmt.Sprintf(" AND status = $%d", len(args))
	}
	if filter.Buyer != "" {
		args = append(args, "%"+strings.ToLower(filter.Buyer)+"%")
		query += fmt.Sprintf(" AND LOWER(buyer_name) LIKE $%d", len(args))
	}
	if filter.From != nil {
		args = append(args, *filter.From)
		query += fmt.Sprintf(" AND created_at >= $%d", len(args))
	}
	if filter.To != nil {
		args = append(args, *filter.To)
		query += fmt.Sprintf(" AND created_at <= $%d", len(args))
	}
	query += " ORDER BY created_at DESC"

	rows, err := r.db.QueryContext(context.Background(), query, args...)
	if err != nil {
		return nil, fmt.Errorf("list orders by seller: %w", err)
	}
	defer rows.Close()

	var orders []domain.Order
	for rows.Next() {
		order, err := scanOrder(rows)
		if err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}
	return orders, rows.Err()
}

func (r *PostgresRepository) GetOrderByID(orderID string) (domain.Order, error) {
	row := r.db.QueryRowContext(context.Background(), `
		SELECT id, seller_id, buyer_id, buyer_name, buyer_email, status, created_at, items
		FROM orders WHERE id = $1`, orderID)

	order, err := scanOrder(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Order{}, ErrNotFound
	}
	if err != nil {
		return domain.Order{}, err
	}
	return order, nil
}

func (r *PostgresRepository) UpdateStatus(orderID string, status domain.OrderStatus) (domain.Order, error) {
	result, err := r.db.ExecContext(context.Background(),
		`UPDATE orders SET status = $1 WHERE id = $2`, string(status), orderID)
	if err != nil {
		return domain.Order{}, fmt.Errorf("update order status: %w", err)
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return domain.Order{}, ErrNotFound
	}
	return r.GetOrderByID(orderID)
}

// rowScanner abstracts over *sql.Row and *sql.Rows so scanOrder works for
// both a single lookup (QueryRowContext) and an iterated list (QueryContext).
type rowScanner interface {
	Scan(dest ...interface{}) error
}

func scanOrder(row rowScanner) (domain.Order, error) {
	var (
		order     domain.Order
		itemsJSON []byte
	)
	if err := row.Scan(
		&order.ID, &order.SellerID,
		&order.Buyer.ID, &order.Buyer.Name, &order.Buyer.Email,
		&order.Status, &order.CreatedAt, &itemsJSON,
	); err != nil {
		return domain.Order{}, err
	}
	if err := json.Unmarshal(itemsJSON, &order.Items); err != nil {
		return domain.Order{}, fmt.Errorf("decode order items: %w", err)
	}
	return order, nil
}

// --- Questions ---

func (r *PostgresRepository) CreateQuestion(question domain.Question) error {
	repliesJSON, err := json.Marshal(question.Replies)
	if err != nil {
		return fmt.Errorf("encode replies: %w", err)
	}

	_, err = r.db.ExecContext(context.Background(), `
		INSERT INTO questions (id, order_id, seller_id, product_id, body, status, created_at, resolved_at, replies)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		question.ID, question.OrderID, question.SellerID, question.ProductID,
		question.Body, string(question.Status), question.CreatedAt, question.ResolvedAt, repliesJSON,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrAlreadyExists
		}
		return fmt.Errorf("create question: %w", err)
	}
	return nil
}

func (r *PostgresRepository) GetQuestionByID(questionID string) (domain.Question, error) {
	row := r.db.QueryRowContext(context.Background(), `
		SELECT id, order_id, seller_id, product_id, body, status, created_at, resolved_at, replies
		FROM questions WHERE id = $1`, questionID)

	question, err := scanQuestion(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Question{}, ErrNotFound
	}
	if err != nil {
		return domain.Question{}, err
	}
	return question, nil
}

// AddReply is read-modify-write inside a transaction: replies live in a
// JSONB column (not a separate table) to mirror the simple slice shape
// MemoryRepository uses, so appending requires locking the row, decoding
// the current array, appending, and writing it back.
func (r *PostgresRepository) AddReply(questionID string, reply domain.Reply) (domain.Question, error) {
	ctx := context.Background()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Question{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	var repliesJSON []byte
	err = tx.QueryRowContext(ctx, `SELECT replies FROM questions WHERE id = $1 FOR UPDATE`, questionID).Scan(&repliesJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Question{}, ErrNotFound
	}
	if err != nil {
		return domain.Question{}, fmt.Errorf("lock question: %w", err)
	}

	var replies []domain.Reply
	if err := json.Unmarshal(repliesJSON, &replies); err != nil {
		return domain.Question{}, fmt.Errorf("decode replies: %w", err)
	}
	replies = append(replies, reply)

	updatedJSON, err := json.Marshal(replies)
	if err != nil {
		return domain.Question{}, fmt.Errorf("encode replies: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `UPDATE questions SET replies = $1 WHERE id = $2`, updatedJSON, questionID); err != nil {
		return domain.Question{}, fmt.Errorf("update replies: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return domain.Question{}, fmt.Errorf("commit tx: %w", err)
	}

	return r.GetQuestionByID(questionID)
}

func (r *PostgresRepository) Resolve(questionID string, resolvedAt string) (domain.Question, error) {
	parsed, err := time.Parse(time.RFC3339, resolvedAt)
	if err != nil {
		return domain.Question{}, fmt.Errorf("parse resolvedAt: %w", err)
	}

	result, err := r.db.ExecContext(context.Background(), `
		UPDATE questions SET status = $1, resolved_at = $2 WHERE id = $3`,
		string(domain.QuestionResolved), parsed, questionID,
	)
	if err != nil {
		return domain.Question{}, fmt.Errorf("resolve question: %w", err)
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return domain.Question{}, ErrNotFound
	}
	return r.GetQuestionByID(questionID)
}

func (r *PostgresRepository) ListByOrder(orderID string) ([]domain.Question, error) {
	return r.queryQuestions(`
		SELECT id, order_id, seller_id, product_id, body, status, created_at, resolved_at, replies
		FROM questions WHERE order_id = $1`, orderID)
}

func (r *PostgresRepository) ListUnresolved() ([]domain.Question, error) {
	return r.queryQuestions(`
		SELECT id, order_id, seller_id, product_id, body, status, created_at, resolved_at, replies
		FROM questions WHERE status = $1`, string(domain.QuestionOpen))
}

func (r *PostgresRepository) queryQuestions(query string, arg interface{}) ([]domain.Question, error) {
	rows, err := r.db.QueryContext(context.Background(), query, arg)
	if err != nil {
		return nil, fmt.Errorf("list questions: %w", err)
	}
	defer rows.Close()

	var questions []domain.Question
	for rows.Next() {
		question, err := scanQuestion(rows)
		if err != nil {
			return nil, err
		}
		questions = append(questions, question)
	}
	return questions, rows.Err()
}

func scanQuestion(row rowScanner) (domain.Question, error) {
	var (
		question    domain.Question
		productID   sql.NullString
		resolvedAt  sql.NullTime
		repliesJSON []byte
	)
	if err := row.Scan(
		&question.ID, &question.OrderID, &question.SellerID, &productID,
		&question.Body, &question.Status, &question.CreatedAt, &resolvedAt, &repliesJSON,
	); err != nil {
		return domain.Question{}, err
	}
	if productID.Valid {
		question.ProductID = &productID.String
	}
	if resolvedAt.Valid {
		question.ResolvedAt = &resolvedAt.Time
	}
	if err := json.Unmarshal(repliesJSON, &question.Replies); err != nil {
		return domain.Question{}, fmt.Errorf("decode question replies: %w", err)
	}
	return question, nil
}

// isUniqueViolation is intentionally driver-agnostic: it checks the SQLSTATE
// convention (23505) shared by postgres drivers via the error's message,
// since database/sql itself has no driver-independent error type for this.
// A production build would switch on the concrete driver error type
// (e.g. *pgconn.PgError) instead of string matching.
func isUniqueViolation(err error) bool {
	return strings.Contains(err.Error(), "23505") || strings.Contains(strings.ToLower(err.Error()), "duplicate key")
}

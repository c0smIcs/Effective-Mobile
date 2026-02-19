package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/c0smIcs/Effective-Mobile/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SubscriptionRepo struct {
	pool *pgxpool.Pool
}

func NewSubscriptionRepo(pool *pgxpool.Pool) *SubscriptionRepo {
	return &SubscriptionRepo{
		pool: pool,
	}
}

func (sr *SubscriptionRepo) Create(ctx context.Context, sub domain.Subscription) error {
	query := "INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date) VALUES ($1, $2, $3, $4, $5, $6)"

	_, err := sr.pool.Exec(ctx, query, sub.ID, sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate)
	if err != nil {
		return err
	}

	return nil
}

func (sr *SubscriptionRepo) GetByID(ctx context.Context, id uuid.UUID) (domain.Subscription, error) {
	var sub domain.Subscription
	query := "SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions WHERE id = $1"

	err := sr.pool.QueryRow(ctx, query, id).Scan(&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID, &sub.StartDate, &sub.EndDate)
	if err != nil {
		return domain.Subscription{}, err
	}

	return sub, nil
}

func (sr *SubscriptionRepo) Update(ctx context.Context, sub domain.Subscription) error {
	query := "UPDATE subscriptions SET service_name = $1, price = $2, start_date = $3, end_date = $4 WHERE id = $5 AND user_id = $6"

	res, err := sr.pool.Exec(ctx, query, sub.ServiceName, sub.Price, sub.StartDate, sub.EndDate, sub.ID, sub.UserID)
	if err != nil {
		return fmt.Errorf("не удалось выполнить обновление: %w", err)
	}

	found := res.RowsAffected()
	if found == 0 {
		return fmt.Errorf("не найдено id: %v", sub.ID)
	}

	return nil
}

func (sr *SubscriptionRepo) Delete(ctx context.Context, id uuid.UUID) error {
	query := "DELETE FROM subscriptions WHERE id = $1"

	res, err := sr.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("не удалось выполнить удаление: %w", err)
	}

	found := res.RowsAffected()
	if found == 0 {
		return fmt.Errorf("не найдено id: %v", id)
	}

	return nil
}

func (sr *SubscriptionRepo) List(ctx context.Context) ([]domain.Subscription, error) {
	query := "SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions"

	rows, err := sr.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	subs := make([]domain.Subscription, 0)

	for rows.Next() {
		var s domain.Subscription
		err := rows.Scan(&s.ID, &s.ServiceName, &s.Price, &s.UserID, &s.StartDate, &s.EndDate)
		if err != nil {
			return nil, err
		}

		subs = append(subs, s)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return subs, nil
}

func (sr *SubscriptionRepo) GetStats(ctx context.Context, userID uuid.UUID, serviceName string, from time.Time, to time.Time) (int, error) {
	searchPattern := "%" + serviceName + "%"

	query := `
		SELECT COALESCE(SUM(price), 0)
		FROM subscriptions
		WHERE user_id = $1
			AND service_name ILIKE $2
			AND start_date >= $3
			AND (end_date <= $4 OR end_date IS NULL)
	`

	var total int
	err := sr.pool.QueryRow(ctx, query, userID, searchPattern, from, to).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("failed to get stats: %w", err)
	}

	return total, nil
}

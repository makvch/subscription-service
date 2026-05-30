package repository

import (
	"context"
	"database/sql"
	"fmt" // <-- Обязательно нужен для динамического SQL

	"github.com/makvch/subscription-service/internal/models"
)

type SubscriptionRepo struct {
	db *sql.DB
}

func NewSubscriptionRepo(db *sql.DB) *SubscriptionRepo {
	return &SubscriptionRepo{db: db}
}

// 1. CREATE (Создание)
func (r *SubscriptionRepo) Create(ctx context.Context, sub *models.Subscription) error {
	query := `
        INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date)
        VALUES (gen_random_uuid(), $1, $2, $3, $4, $5)
        RETURNING id`
	return r.db.QueryRowContext(ctx, query, sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate).Scan(&sub.ID)
}

// 2. LIST (Получение всех)
func (r *SubscriptionRepo) GetAll(ctx context.Context) ([]models.Subscription, error) {
	query := `SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []models.Subscription
	for rows.Next() {
		var s models.Subscription
		var nullEndDate sql.NullTime
		if err := rows.Scan(&s.ID, &s.ServiceName, &s.Price, &s.UserID, &s.StartDate, &nullEndDate); err != nil {
			return nil, err
		}
		if nullEndDate.Valid {
			s.EndDate = &nullEndDate.Time
		}
		subs = append(subs, s)
	}
	return subs, nil
}

// 3. READ (Получение одной по ID)
func (r *SubscriptionRepo) GetByID(ctx context.Context, id string) (*models.Subscription, error) {
	query := `SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions WHERE id = $1`
	var s models.Subscription
	var nullEndDate sql.NullTime

	err := r.db.QueryRowContext(ctx, query, id).Scan(&s.ID, &s.ServiceName, &s.Price, &s.UserID, &s.StartDate, &nullEndDate)
	if err != nil {
		return nil, err
	}
	if nullEndDate.Valid {
		s.EndDate = &nullEndDate.Time
	}
	return &s, nil
}

// 4. UPDATE (Обновление)
func (r *SubscriptionRepo) Update(ctx context.Context, id string, sub *models.Subscription) error {
	query := `
        UPDATE subscriptions 
        SET service_name = $1, price = $2, user_id = $3, start_date = $4, end_date = $5 
        WHERE id = $6`
	_, err := r.db.ExecContext(ctx, query, sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate, id)
	return err
}

// 5. DELETE (Удаление)
func (r *SubscriptionRepo) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM subscriptions WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

// 6. Получение с фильтрами для калькулятора (Динамический SQL)
func (r *SubscriptionRepo) GetFiltered(ctx context.Context, userID, serviceName string) ([]models.Subscription, error) {
	query := `SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions WHERE 1=1`
	var args []interface{}
	argID := 1 // Счетчик аргументов для PostgreSQL ($1, $2...)

	// Если передали userID, добавляем его в запрос
	if userID != "" {
		query += fmt.Sprintf(" AND user_id = $%d", argID)
		args = append(args, userID)
		argID++
	}

	// Если передали serviceName, тоже добавляем
	if serviceName != "" {
		query += fmt.Sprintf(" AND service_name = $%d", argID)
		args = append(args, serviceName)
		argID++
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []models.Subscription
	for rows.Next() {
		var s models.Subscription
		var nullEndDate sql.NullTime
		if err := rows.Scan(&s.ID, &s.ServiceName, &s.Price, &s.UserID, &s.StartDate, &nullEndDate); err != nil {
			return nil, err
		}
		if nullEndDate.Valid {
			s.EndDate = &nullEndDate.Time
		}
		subs = append(subs, s)
	}
	return subs, nil
}

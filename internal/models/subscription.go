package models

import (
	"time"
)

// Subscription описывает модель подписки в нашей системе
type Subscription struct {
	ID          string     `json:"id"`
	ServiceName string     `json:"service_name"`
	Price       int        `json:"price"`
	UserID      string     `json:"user_id"`
	StartDate   time.Time  `json:"start_date"`         // В базе храним нормальную дату
	EndDate     *time.Time `json:"end_date,omitempty"` // Указатель, так как дата окончания опциональна
}

// CreateSubscriptionRequest описывает то, что присылает пользователь при создании (по ТЗ)
type CreateSubscriptionRequest struct {
	ServiceName string `json:"service_name"`
	Price       int    `json:"price"`
	UserID      string `json:"user_id"`
	StartDate   string `json:"start_date"` // В JSON приходит строка вида "07-2025"
	EndDate     string `json:"end_date,omitempty"`
}

// CalculateRequest — то, что приходит от пользователя для подсчета
type CalculateRequest struct {
	UserID      string `json:"user_id,omitempty"`      // Опционально
	ServiceName string `json:"service_name,omitempty"` // Опционально
	StartPeriod string `json:"start_period"`           // MM-YYYY
	EndPeriod   string `json:"end_period"`             // MM-YYYY
}

// CalculateResponse — наш ответ с суммой
type CalculateResponse struct {
	TotalCost int `json:"total_cost"`
}

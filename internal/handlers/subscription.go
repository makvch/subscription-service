package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/makvch/subscription-service/internal/models"
	"github.com/makvch/subscription-service/internal/repository"
)

type SubscriptionHandler struct {
	repo *repository.SubscriptionRepo
}

func NewSubscriptionHandler(repo *repository.SubscriptionRepo) *SubscriptionHandler {
	return &SubscriptionHandler{repo: repo}
}

// CREATE
func (h *SubscriptionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.CreateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный формат JSON", http.StatusBadRequest)
		return
	}

	startDate, err := time.Parse("01-2006", req.StartDate)
	if err != nil {
		http.Error(w, "Неверный формат start_date", http.StatusBadRequest)
		return
	}

	sub := &models.Subscription{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      req.UserID,
		StartDate:   startDate,
	}

	if req.EndDate != "" {
		endDate, err := time.Parse("01-2006", req.EndDate)
		if err == nil {
			sub.EndDate = &endDate
		}
	}

	if err := h.repo.Create(r.Context(), sub); err != nil {
		http.Error(w, "Ошибка БД", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(sub)
}

// LIST
func (h *SubscriptionHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	subs, err := h.repo.GetAll(r.Context())
	if err != nil {
		http.Error(w, "Ошибка БД", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(subs)
}

// READ
func (h *SubscriptionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id") // Берем ID из URL
	sub, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		http.Error(w, "Подписка не найдена", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sub)
}

// UPDATE
func (h *SubscriptionHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req models.CreateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный формат", http.StatusBadRequest)
		return
	}

	startDate, _ := time.Parse("01-2006", req.StartDate)
	sub := &models.Subscription{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      req.UserID,
		StartDate:   startDate,
	}

	if req.EndDate != "" {
		endDate, _ := time.Parse("01-2006", req.EndDate)
		sub.EndDate = &endDate
	}

	if err := h.repo.Update(r.Context(), id, sub); err != nil {
		http.Error(w, "Ошибка БД", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"updated"}`))
}

// DELETE
func (h *SubscriptionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.repo.Delete(r.Context(), id); err != nil {
		http.Error(w, "Ошибка БД", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"deleted"}`))
}

// CalculateCost - подсчет стоимости подписок за период (Пункт 2 из ТЗ)
func (h *SubscriptionHandler) CalculateCost(w http.ResponseWriter, r *http.Request) {
	var req models.CalculateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный формат JSON", http.StatusBadRequest)
		return
	}

	// Парсим даты начала и конца нужного периода (формат MM-YYYY)
	startPeriod, err := time.Parse("01-2006", req.StartPeriod)
	if err != nil {
		http.Error(w, "Неверный формат start_period", http.StatusBadRequest)
		return
	}
	endPeriod, err := time.Parse("01-2006", req.EndPeriod)
	if err != nil {
		http.Error(w, "Неверный формат end_period", http.StatusBadRequest)
		return
	}

	// Получаем подписки из БД с учетом фильтров (если они есть)
	subs, err := h.repo.GetFiltered(r.Context(), req.UserID, req.ServiceName)
	if err != nil {
		http.Error(w, "Ошибка БД при фильтрации", http.StatusInternalServerError)
		return
	}

	var totalCost int

	// МАГИЯ АЛГОРИТМА: Проверяем каждую подписку
	for _, sub := range subs {
		// Идем по каждому месяцу запрошенного периода
		currentMonth := startPeriod

		for !currentMonth.After(endPeriod) {
			// Проверяем, была ли подписка активна в этот месяц
			// 1. Подписка должна была начаться ДО или В ЭТОТ же месяц
			isStarted := !sub.StartDate.After(currentMonth)

			// 2. Подписка не должна была закончиться ДО этого месяца
			// Если EndDate == nil, значит она активна всегда (бесконечная)
			isNotEnded := sub.EndDate == nil || !sub.EndDate.Before(currentMonth)

			if isStarted && isNotEnded {
				totalCost += sub.Price
			}

			// Переходим к следующему месяцу (+1 месяц)
			currentMonth = currentMonth.AddDate(0, 1, 0)
		}
	}

	// Возвращаем результат
	resp := models.CalculateResponse{
		TotalCost: totalCost,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

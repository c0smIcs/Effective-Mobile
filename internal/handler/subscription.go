package handler

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/c0smIcs/Effective-Mobile/internal/domain"
	"github.com/c0smIcs/Effective-Mobile/internal/repository"
	"github.com/google/uuid"
)

type SubscriptionHandler struct {
	Repo *repository.SubscriptionRepo
}

// Create godoc
// @Summary      Создать подписку
// @Description  Создает новую запись о подписке в базе данных
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        input body handler.CreateSubscriptionRequest true "Данные подписки"
// @Success      201  {object}  handler.CreateSubscriptionResponse
// @Failure      400  {string}  string "Неверный формат данных"
// @Router       /subscriptions [post]
func (sh *SubscriptionHandler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	var req CreateSubscriptionRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Error("ошибка в декодировании", "err", err)
		http.Error(w, "недействительный json"+err.Error(), http.StatusBadRequest)
		return
	}

	userUUID, err := uuid.Parse(req.UserID)
	if err != nil {
		slog.Error("ошибка парсинга id пользователя", "err", err)
		http.Error(w, "недействительный формат user_id", http.StatusBadRequest)
		return
	}

	startDate, err := time.Parse("01-2006", req.StartDate)
	if err != nil {
		slog.Error("ошибка парсинга даты, используй MM-YYYY", "err", err, "start_date", startDate)
		http.Error(w, "недействительный start_date, используй MM-YYYY", http.StatusBadRequest)
		return
	}

	var endDate *time.Time
	if req.EndDate != nil && *req.EndDate != "" {
		parseEnd, err := time.Parse("01-2006", *req.EndDate)
		if err != nil {
			slog.Error("ошибка парсинга даты", "err", err, "end_date", endDate)
			http.Error(w, "недействительный end_date", http.StatusBadRequest)
			return
		}
		endDate = &parseEnd
	}

	sub := domain.Subscription{
		ID:          uuid.New(),
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      userUUID,
		StartDate:   startDate,
		EndDate:     endDate,
	}

	err = sh.Repo.Create(r.Context(), sub)
	if err != nil {
		slog.Error("Ошибка при создании репозитория", "err", err)
		http.Error(w, "ошибка при создании бд", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	resp := CreateSubscriptionResponse{
		ID: sub.ID.String(),
	}

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		slog.Error("Ошибка кодирования JSON", "err", err)
		http.Error(w, "недействительный json", http.StatusBadRequest)
		return
	}
}

// Read godoc
// @Summary      Получить подписку по ID
// @Description  Возвращает данные одной конкретной подписки по её UUID
// @Tags         subscriptions
// @Produce      json
// @Param        id   path      string  true  "UUID подписки"
// @Success      200  {object}  handler.SubscriptionResponse
// @Failure      400  {string}  string "Неверный формат ID"
// @Failure      404  {string}  string "Подписка не найдена"
// @Router       /subscriptions/{id} [get]
func (sh *SubscriptionHandler) Read(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.PathValue("id")
	if idStr == "" {
		slog.Warn("id пустой", "id", idStr)
		http.Error(w, "отсутствует id подписки", http.StatusBadRequest)
		return
	}

	subID, err := uuid.Parse(idStr)
	if err != nil {
		slog.Warn("Неверный формат UUID в запросе на чтение", "id", idStr)
		http.Error(w, "неверный формат ID", http.StatusBadRequest)
		return
	}

	sub, err := sh.Repo.GetByID(r.Context(), subID)
	if err != nil {
		slog.Error("Не удалось получить подписку из базы данных", "id", subID, "err", err)
		http.Error(w, "внутренняя ошибка", http.StatusInternalServerError)
		return
	}

	var endDateStr *string
	if sub.EndDate != nil {
		formatted := sub.EndDate.Format("01-2006")
		endDateStr = &formatted
	}

	response := SubscriptionResponse{
		ID:          sub.ID.String(),
		ServiceName: sub.ServiceName,
		Price:       sub.Price,
		UserID:      sub.UserID.String(),
		StartDate:   sub.StartDate.Format("01-2006"),
		EndDate:     endDateStr,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		slog.Error("Ошибка кодирования JSON", "err", err)
		http.Error(w, "недействительный json", http.StatusBadRequest)
	}
}

// Update godoc
// @Summary      Обновить подписку
// @Description  Обновляет данные существующей подписки. ID передается в пути, данные — в теле запроса.
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        id     path    string  true  "UUID подписки"
// @Param        input  body    handler.SubscriptionRequest true "Новые данные подписки"
// @Success      200    {string} string "Подписка успешно обновлена"
// @Failure      400    {string} string "Недействительный JSON или неверный формат данных"
// @Failure      404    {string} string "Подписка не найдена"
// @Router       /subscriptions/{id} [put]
func (sh *SubscriptionHandler) Update(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.PathValue("id")
	if idStr == "" {
		slog.Error("id пустой", "id", idStr)
		http.Error(w, "отсутствует id подписки", http.StatusBadRequest)
		return
	}

	subID, err := uuid.Parse(idStr)
	if err != nil {
		slog.Error("Неверный формат ID в пути", "id_str", idStr, "err", err)
		http.Error(w, "Неверный формат ID", http.StatusBadRequest)
		return
	}
	slog.Info("Попытка обновления подписки", slog.String("id", subID.String()))

	var updateSubscriptionRequest SubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&updateSubscriptionRequest); err != nil {
		slog.Error("ошибка декодирования", "err", err)
		http.Error(w, "недействительный JSON", http.StatusBadRequest)
		return
	}

	serviceName := updateSubscriptionRequest.ServiceName
	if serviceName == "" {
		slog.Error("мя сервиса пустое", "serviceName", serviceName)
		http.Error(w, "имя сервиса пустое", http.StatusBadRequest)
		return
	}

	userID, err := uuid.Parse(updateSubscriptionRequest.UserID)
	if err != nil {
		slog.Error("ошибка парсинга user_id", "user_id", userID)
		http.Error(w, "недействительный формат user_id", http.StatusBadRequest)
		return
	}

	price := updateSubscriptionRequest.Price
	if price < 0 {
		slog.Error("цена отрицательное", "price", price)
		http.Error(w, "цена отрицательное", http.StatusBadRequest)
		return
	}

	startDate, err := time.Parse("01-2006", updateSubscriptionRequest.StartDate)
	if err != nil {
		slog.Error("ошибка парсинга даты start_date", "err", err, "start_date", startDate)
		http.Error(w, "недействительный start_date, используйте MM-YYYY", http.StatusBadRequest)
		return
	}

	var endDate *time.Time
	if updateSubscriptionRequest.EndDate != nil && *updateSubscriptionRequest.EndDate != "" {
		parsedEnd, err := time.Parse("01-2006", *updateSubscriptionRequest.EndDate)
		if err != nil {
			slog.Error("ошибка парсинга даты end_date", "err", err, "end_date", endDate)
			http.Error(w, "недействительный end_date", http.StatusBadRequest)
			return
		}
		endDate = &parsedEnd
	}

	sub := domain.Subscription{
		ID:          subID,
		UserID:      userID,
		ServiceName: serviceName,
		Price:       price,
		StartDate:   startDate,
		EndDate:     endDate,
	}

	err = sh.Repo.Update(r.Context(), sub)
	if err != nil {
		slog.Error("ошибка при обновлении БД", "err", err, "sub", sub)
		http.Error(w, "ошибка при обновлении БД", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(map[string]string{"status": "updated", "id": sub.ID.String()}); err != nil {
		slog.Error("Ошибка кодирования JSON", "err", err)
		http.Error(w, "недействительный json", http.StatusBadRequest)
	}
}

// Delete godoc
// @Summary      Удалить подписку
// @Description  Удаляет запись о подписке из системы по её ID
// @Tags         subscriptions
// @Param        id   path      string  true  "UUID подписки"
// @Success      204  {string}  string "Запись успешно удалена"
// @Failure      400  {string}  string "Неверный формат ID"
// @Failure      404  {string}  string "Запись не найдена"
// @Router       /subscriptions/{id} [delete]
func (sh *SubscriptionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.PathValue("id")
	if idStr == "" {
		slog.Error("id пустое", "id", idStr)
		http.Error(w, "отсутствует id подписки", http.StatusBadRequest)
		return
	}

	subID, err := uuid.Parse(idStr)
	if err != nil {
		slog.Error("ошибка парсинга id", "err", err, "id", subID)
		http.Error(w, "Неверный формат ID", http.StatusBadRequest)
		return
	}

	fmt.Printf("Запись с ID: %v успешно удалена", subID)
	err = sh.Repo.Delete(r.Context(), subID)
	if err != nil {
		slog.Error("Ошибка при удалении в БД", "id", subID.String(), "err", err)
		http.Error(w, "ошибка при удалении id", http.StatusBadRequest)
		return
	}

	slog.Info("Запись успешно удалена", slog.String("id", subID.String()))

	w.WriteHeader(http.StatusNoContent)
}

// List godoc
// @Summary      Получить все подписки
// @Description  Возвращает полный список всех подписок в базе данных
// @Tags         subscriptions
// @Produce      json
// @Success      200  {array}   handler.SubscriptionResponse
// @Failure      500  {string}  string "Внутренняя ошибка сервера"
// @Router       /subscriptions [get]
func (sh *SubscriptionHandler) List(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Метод не разрешен", http.StatusBadRequest)
		return
	}

	subs, err := sh.Repo.List(r.Context())
	if err != nil {
		slog.Error("ошибка репозитория", "err", err, "subs", subs)
		http.Error(w, "не удалось вернуть список", http.StatusBadRequest)
		return
	}

	response := make([]SubscriptionResponse, 0, len(subs))
	for _, s := range subs {
		var endDatePtr *string
		if s.EndDate != nil {
			str := s.EndDate.Format("01-2006")
			endDatePtr = &str
		}

		response = append(response, SubscriptionResponse{
			ID:          s.ID.String(),
			ServiceName: s.ServiceName,
			Price:       s.Price,
			UserID:      s.UserID.String(),
			StartDate:   s.StartDate.Format("01-2006"),
			EndDate:     endDatePtr,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		slog.Error("Ошибка кодирования JSON", "err", err)
		http.Error(w, "недействительный json", http.StatusBadRequest)
	}
}

// Stats godoc
// @Summary      Получить статистику
// @Tags         subscriptions
// @Produce      json
// @Param        user_id  query     string  true  "UUID пользователя"
// @Param        service  query     string  false "Фильтр по сервису"
// @Param        from     query     string  false "Начало периода MM-YYYY"
// @Param        to       query     string  false "Конец периода MM-YYYY"
// @Success      200      {object}  map[string]int "total_price"
// @Router       /subscriptions/stats [get]
func (sh *SubscriptionHandler) Stats(w http.ResponseWriter, r *http.Request) {
	slog.Info("Запрос статистики",
		slog.String("user_id", r.URL.Query().Get("user_id")),
		slog.String("service", r.URL.Query().Get("service")),
	)

	if r.Method != http.MethodGet {
		http.Error(w, "метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	userID, err := uuid.Parse(r.URL.Query().Get("user_id"))
	if err != nil {
		http.Error(w, "некорректный user_id", http.StatusBadRequest)
		return
	}

	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")

	from, _ := time.Parse("01-2006", "01-2000")
	to := time.Now().AddDate(10, 0, 0)

	if fromStr != "" {
		f, err := time.Parse("01-2006", fromStr)
		if err == nil {
			from = f
		} else {
			http.Error(w, "неверный формат даты from", http.StatusBadRequest)
			return
		}
	}

	if toStr != "" {
		if t, err := time.Parse("01-2006", toStr); err == nil {
			to = t
		}
	}

	svcName := r.URL.Query().Get("service")

	total, err := sh.Repo.GetStats(r.Context(), userID, svcName, from, to)
	if err != nil {
		slog.Error("Stats error", "err", err)
		http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]int{"total_price": total}); err != nil {
		slog.Error("Ошибка кодирования JSON", "err", err)
		http.Error(w, "недействительный json", http.StatusBadRequest)
	}
}

package httpserver

import (
	"encoding/json"
	"log"
	"net/http"

	"wb-l0-orders-service/api/dto"
	"wb-l0-orders-service/usecase"
)

type Handlers struct {
	service *usecase.OrderService
}

func NewHandlers(service *usecase.OrderService) *Handlers {
	return &Handlers{service: service}
}

func (h *Handlers) HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"cacheSize": h.service.GetCacheSize(),
		"status":    "ok",
	})
}

func (h *Handlers) GetOrderHandler(w http.ResponseWriter, r *http.Request) {
	h.setupCORSHeaders(w)
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	if r.Method != "GET" {
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	orderID := h.extractOrderID(r)
	if orderID == "" {
		http.Error(w, "Требуется ID заказа", http.StatusBadRequest)
		return
	}

	log.Printf("Получен запрос для заказа: %s", orderID)
	orderData, err := h.service.GetOrder(orderID)
	if err != nil {
		log.Printf("Заказ не найден: %s, ошибка: %v", orderID, err)
		http.Error(w, "Заказ не найден", http.StatusNotFound)
		return
	}

	dtoOrder := dto.FromDomain(orderData)
	h.sendJSONResponse(w, dtoOrder, orderID)
}

func (h *Handlers) NotFoundHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{
		"error": "Endpoint not found",
	})
}

func (h *Handlers) setupCORSHeaders(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

func (h *Handlers) extractOrderID(r *http.Request) string {
	path := r.URL.Path
	if len(path) <= 7 {
		return ""
	}
	return path[7:]
}

func (h *Handlers) sendJSONResponse(w http.ResponseWriter, data interface{}, orderID string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	jsonEncoder := json.NewEncoder(w)
	jsonEncoder.SetIndent("", "  ")
	if err := jsonEncoder.Encode(data); err != nil {
		log.Printf("Ошибка кодирования заказа: %v", err)
		http.Error(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
		return
	}
	log.Printf("Заказ %s успешно отправлен", orderID)
}

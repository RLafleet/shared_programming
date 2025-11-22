package transport

import {
	"encoding/json"
	"net/http"
	"github.com/gotilla/mux"
	"orderservice2\pkg\orderservice\models\models.go"
	"orderservice2\pkg\orderservice\service\service.go"
}

type Handler struct {
	service *service.Service
}

func NewHandler(svc *service.Service) *Handler {
	return &Handler{service: svc}
}

func (h *Handler) createOrder(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Поступил новый заказ")

	var req models.CreateOrderRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный формат данных", http.StatusBadRequest)
		return
	}

	order, err := h.service.CreateOrder(&req)
	if err != nil {
		
	}
}
package transport

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	log "github.com/sirupsen/logrus"

	"orderService/pkg/orderservice/models"
	"orderService/pkg/orderservice/service"
)

// Handler содержит обработчики HTTP запросов
type Handler struct {
	service *service.Service
}

// NewHandler создает новый HTTP handler
func NewHandler(svc *service.Service) *Handler {
	return &Handler{service: svc}
}

// Router создает и настраивает роутер с переданным сервисом
func Router(svc *service.Service) *mux.Router {
	h := NewHandler(svc)

	r := mux.NewRouter()

	r.HandleFunc("/", loggingMiddleware(h.rootHandler)).Methods(http.MethodGet)

	s := r.PathPrefix("/api/v1").Subrouter()

	// Новые endpoints для управления заказами
	s.HandleFunc("/orders", loggingMiddleware(h.createOrder)).Methods(http.MethodPost)
	s.HandleFunc("/orders", loggingMiddleware(h.getUserOrders)).Methods(http.MethodGet)
	s.HandleFunc("/order/{id}", loggingMiddleware(h.getOrder)).Methods(http.MethodGet)
	s.HandleFunc("/products", loggingMiddleware(h.getAllProducts)).Methods(http.MethodGet)
	s.HandleFunc("/product/{id}", loggingMiddleware(h.getProduct)).Methods(http.MethodGet)

	// Старые endpoints (для обратной совместимости)
	s.HandleFunc("/hello-world", loggingMiddleware(helloWorld)).Methods(http.MethodGet)
	s.HandleFunc("/kitty", loggingMiddleware(getKitty)).Methods(http.MethodGet)

	return r
}

// rootHandler обрабатывает корневой запрос
func (h *Handler) rootHandler(w http.ResponseWriter, _ *http.Request) {
	response := map[string]interface{}{
		"message": "Orders API Service",
		"version": "1.0",
		"endpoints": []string{
			"POST /api/v1/orders - Create order",
			"GET /api/v1/orders?user_id={id} - Get user orders",
			"GET /api/v1/order/{id} - Get order by ID",
			"GET /api/v1/products - Get all products",
			"GET /api/v1/product/{id} - Get product by ID",
		},
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// createOrder обрабатывает создание нового заказа
func (h *Handler) createOrder(w http.ResponseWriter, r *http.Request) {
	var req models.CreateOrderRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	order, err := h.service.CreateOrder(&req)
	if err != nil {
		switch err {
		case models.ErrInvalidUserID, models.ErrEmptyItems, models.ErrInvalidProductID, models.ErrInvalidQuantity:
			http.Error(w, err.Error(), http.StatusBadRequest)
		case models.ErrProductNotFound:
			http.Error(w, err.Error(), http.StatusNotFound)
		case models.ErrInsufficientStock:
			http.Error(w, err.Error(), http.StatusConflict)
		default:
			log.WithError(err).Error("Failed to create order")
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(order); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// getOrder обрабатывает получение заказа по ID
func (h *Handler) getOrder(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	orderID := vars["id"]

	order, err := h.service.GetOrder(orderID)
	if err != nil {
		if err == models.ErrOrderNotFound {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			log.WithError(err).Error("Failed to get order")
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(order); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// getUserOrders обрабатывает получение заказов пользователя
func (h *Handler) getUserOrders(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		http.Error(w, "user_id query parameter is required", http.StatusBadRequest)
		return
	}

	orders, err := h.service.GetUserOrders(userID)
	if err != nil {
		log.WithError(err).Error("Failed to get user orders")
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(orders); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// getAllProducts обрабатывает получение всех товаров
func (h *Handler) getAllProducts(w http.ResponseWriter, _ *http.Request) {
	products, err := h.service.GetAllProducts()
	if err != nil {
		log.WithError(err).Error("Failed to get products")
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(products); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// getProduct обрабатывает получение товара по ID
func (h *Handler) getProduct(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	productID := vars["id"]

	product, err := h.service.GetProduct(productID)
	if err != nil {
		if err == models.ErrProductNotFound {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			log.WithError(err).Error("Failed to get product")
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(product); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// Старые handlers для обратной совместимости
func helloWorld(w http.ResponseWriter, _ *http.Request) {
	if _, err := w.Write([]byte("Hello World!")); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

type Kitty struct {
	Name string `json:"name"`
}

func getKitty(w http.ResponseWriter, r *http.Request) {
	nameParam := r.URL.Query().Get("name")

	if nameParam == "" {
		nameParam = "Koт"
	}

	someParam := r.URL.Query().Get("some")

	cat := Kitty{Name: nameParam}

	response := map[string]interface{}{
		"name": cat.Name,
	}
	if someParam != "" {
		response["some"] = someParam
	}

	b, err := json.Marshal(response)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// loggingMiddleware логирует HTTP запросы
func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next(wrapped, r)

		log.WithFields(log.Fields{
			"method":     r.Method,
			"url":        r.URL.Path,
			"status":     wrapped.statusCode,
			"duration":   time.Since(start).String(),
			"user_agent": r.UserAgent(),
			"ip":         r.RemoteAddr,
		}).Info("HTTP request")
	}
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

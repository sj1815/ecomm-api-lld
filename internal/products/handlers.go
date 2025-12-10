package products

import (
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/sj1815/ecomm-api-lld/internal/json"
)

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	// 1. CALL service - > ListProduct
	// 2. Return JSON in an HTTP response

	products, err := h.service.ListProducts(r.Context())
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// products := struct {
	// 	Products []string `json:"products"`
	// }{}

	json.Write(w, http.StatusOK, products)
}

func (h *handler) GetProductByID(w http.ResponseWriter, r *http.Request) {
	// 1. Extract the ID from the URL
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}

	// 2. Call service to get the product
	product, err := h.service.GetProduct(r.Context(), id)
	if err != nil {
		log.Println(err)
		http.Error(w, "Product not found", http.StatusNotFound)
		return
	}

	// 3. Return JSON response
	json.Write(w, http.StatusOK, product)
}

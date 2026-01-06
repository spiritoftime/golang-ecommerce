package products

import (
	"golang-prod-api/internal/json"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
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
	// call the service -> ListProduct
	products, err := h.service.ListProducts(r.Context())
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// //  return JSON in an http response
	// products := struct {
	// 	Products []string `json:"products"`
	// }{}
	json.Write(w, http.StatusOK, products)
}
func (h *handler) FindProductById(w http.ResponseWriter, r *http.Request) {
	idstr := chi.URLParam(r, "id")
	log.Printf("idstr is %s", idstr)
	// Convert string to int64
	id, err := strconv.ParseInt(idstr, 10, 64)
	if err != nil {
		http.Error(w, "invalid product id", http.StatusBadRequest)
		return
	}
	product, err := h.service.FindProductById(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.Write(w, http.StatusOK, product)

}

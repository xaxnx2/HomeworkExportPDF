package Handler

import (
	entity "HOMEWORKAVENGINVAPI/Internal/Entity"
	"HOMEWORKAVENGINVAPI/Internal/Service"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

// func GetVillain(w http.ResponseWriter, r *http.Request) {
// 	villain := Service.GetVillainAll()

//		json.NewEncoder(w).Encode(villain)
//	}
type CustomersHandler struct {
	cusserv *Service.CustomersService
}

func NewInventoryHandler() *CustomersHandler {
	return &CustomersHandler{
		cusserv: Service.NewInventoryService(),
	}
}

func (h *CustomersHandler) GetCustomers(w http.ResponseWriter, r *http.Request) {
	if h.cusserv == nil {
		http.Error(w, "Customer repository is not initialized", http.StatusInternalServerError)
		return
	}

	customers, error := h.cusserv.GetCustomers()
	if error != nil {
		http.Error(w, fmt.Sprintf("Error retrieving Customers: %v", error), http.StatusInternalServerError)
		response := entity.Response{
			StatusCode: http.StatusBadRequest,
			Message:    "Error Getting Inventory",
		}
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(response)
		return
	}

	response := entity.Response{
		StatusCode: http.StatusOK,
		Message:    "Users fetched successfully",
		Data:       customers,
	}

	error = json.NewEncoder(w).Encode(response)
	if error != nil {
		http.Error(w, fmt.Sprintf("Error making response: %v", error), http.StatusNotFound)
		response := entity.Response{
			StatusCode: http.StatusNotFound,
			Message:    "Error Making response",
		}
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(response)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (h *CustomersHandler) GetCustomersByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	if id == "" {
		http.Error(w, "No id found", http.StatusBadRequest)
		return
	}

	if h.cusserv == nil {
		http.Error(w, "Customer repository is not initialized", http.StatusInternalServerError)
		return
	}

	customers, error := h.cusserv.GetCustomersByID(id)
	if error != nil {
		http.Error(w, fmt.Sprintf("Error retrieving Customers: %v", error), http.StatusInternalServerError)
		response := entity.Response{
			StatusCode: http.StatusBadRequest,
			Message:    "Error Getting Inventory",
		}
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(response)
		return
	}

	response := entity.Response{
		StatusCode: http.StatusOK,
		Message:    "Users fetched successfully",
		Data:       customers,
	}

	error = json.NewEncoder(w).Encode(response)
	if error != nil {
		http.Error(w, fmt.Sprintf("Error making response: %v", error), http.StatusNotFound)
		response := entity.Response{
			StatusCode: http.StatusNotFound,
			Message:    "Error Making response",
		}
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(response)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (h *CustomersHandler) CreateCustomer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	var customer entity.Customers

}

func (s *CustomersHandler) UpdateCustomer(id int, name string, email string) {
}

func (s *CustomersHandler) DeleteCustomer(id int) {

}

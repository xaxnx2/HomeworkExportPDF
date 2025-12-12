package Handler

import (
	entity "HOMEWORKAVENGINVAPI/Internal/Entity"
	"HOMEWORKAVENGINVAPI/Internal/Service"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

type CustomersHandler struct {
	cusserv *Service.CustomersService
}

func NewCustomerHandler() *CustomersHandler {
	return &CustomersHandler{
		cusserv: Service.NewCustomerService(),
	}
}

func (h *CustomersHandler) GetCustomers(w http.ResponseWriter, r *http.Request) {
	if h.cusserv == nil {
		http.Error(w, "Customer repository is not initialized", http.StatusInternalServerError)
		return
	}

	if r.Method != http.MethodGet {
		responseErr := entity.Response{
			StatusCode: http.StatusMethodNotAllowed,
			Message:    "Invalid request method. Only Get is allowed.",
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(responseErr)
		return
	}

	customers, error := h.cusserv.GetCustomers()
	if error != nil {
		http.Error(w, fmt.Sprintf("Error retrieving Customers: %v", error), http.StatusInternalServerError)
		responseErr := entity.Response{
			StatusCode: http.StatusBadRequest,
			Message:    "Error Getting Inventory",
		}
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(responseErr)
		return
	}

	response := entity.Response{
		StatusCode: http.StatusOK,
		Message:    "Users fetched successfully",
		Data:       customers,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (h *CustomersHandler) GetCustomersByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	if h.cusserv == nil {
		http.Error(w, "Customer repository is not initialized", http.StatusInternalServerError)
		return
	}

	if id == "" {
		http.Error(w, "No id found", http.StatusBadRequest)
		return
	}

	if r.Method != http.MethodGet {
		responseErr := entity.Response{
			StatusCode: http.StatusMethodNotAllowed,
			Message:    "Invalid request method. Only Get is allowed.",
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(responseErr)
		return
	}

	customers, error := h.cusserv.GetCustomersByID(id)
	if error != nil {
		http.Error(w, fmt.Sprintf("Error retrieving Customers: %v", error), http.StatusInternalServerError)
		responseErr := entity.Response{
			StatusCode: http.StatusBadRequest,
			Message:    "Error Getting Inventory",
		}
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(responseErr)
		return
	}

	response := entity.Response{
		StatusCode: http.StatusOK,
		Message:    "Users fetched successfully",
		Data:       customers,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (h *CustomersHandler) CreateCustomer(w http.ResponseWriter, r *http.Request) {
	if h.cusserv == nil {
		http.Error(w, "Customer repository is not initialized", http.StatusInternalServerError)
		return
	}

	if r.Method != http.MethodPost {
		responseErr := entity.Response{
			StatusCode: http.StatusMethodNotAllowed,
			Message:    "Invalid request method. Only POST is allowed.",
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(responseErr)
		return
	}

	var customer entity.Customers
	err := json.NewDecoder(r.Body).Decode(&customer)
	if err != nil {
		responseErr := entity.Response{
			StatusCode: http.StatusBadRequest,
			Message:    "Invalid JSON Format. Please provide valid data.",
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(responseErr)
		return
	}

	err = h.cusserv.CreateCustomer(customer.Name, customer.Email)
	if err != nil {
		responseErr := entity.Response{
			StatusCode: http.StatusBadRequest,
			Message:    fmt.Sprintf("%v", err),
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(responseErr)
		return
	}
	response := entity.Response{
		StatusCode: http.StatusCreated,
		Message:    "Users Created successfully",
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func (h *CustomersHandler) UpdateCustomer(w http.ResponseWriter, r *http.Request) {
	if h.cusserv == nil {
		http.Error(w, "Customer repository is not initialized", http.StatusInternalServerError)
		return
	}

	if r.Method != http.MethodPut {
		responseErr := entity.Response{
			StatusCode: http.StatusMethodNotAllowed,
			Message:    "Invalid request method. Only Put is allowed.",
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(responseErr)
		return
	}

	var customer entity.Customers
	err := json.NewDecoder(r.Body).Decode(&customer)
	if err != nil {
		responseErr := entity.Response{
			StatusCode: http.StatusBadRequest,
			Message:    "Invalid JSON Format. Please provide valid data.",
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(responseErr)
		return
	}

	err = h.cusserv.UpdateCustomer(customer.ID, customer.Name, customer.Email)
	if err != nil {
		responseErr := entity.Response{
			StatusCode: http.StatusBadRequest,
			Message:    fmt.Sprintf("%v", err),
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(responseErr)
		return
	}

	response := entity.Response{
		StatusCode: http.StatusNoContent,
		Message:    "Users Updated successfully",
	}
	w.WriteHeader(http.StatusNoContent)
	json.NewEncoder(w).Encode(response)
}

func (h *CustomersHandler) DeleteCustomer(w http.ResponseWriter, r *http.Request) {
	if h.cusserv == nil {
		http.Error(w, "Customer repository is not initialized", http.StatusInternalServerError)
		return
	}

	if r.Method != http.MethodDelete {
		responseErr := entity.Response{
			StatusCode: http.StatusMethodNotAllowed,
			Message:    "Invalid request method. Only Put is allowed.",
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(responseErr)
		return
	}

	var customer entity.Customers
	err := json.NewDecoder(r.Body).Decode(&customer)
	if err != nil {
		responseErr := entity.Response{
			StatusCode: http.StatusBadRequest,
			Message:    "Invalid JSON Format. Please provide valid data.",
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(responseErr)
		return
	}

	err = h.cusserv.DeleteCustomer(customer.ID)
	if err != nil {
		responseErr := entity.Response{
			StatusCode: http.StatusBadRequest,
			Message:    fmt.Sprintf("%v", err),
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(responseErr)
		return
	}

	response := entity.Response{
		StatusCode: http.StatusNoContent,
		Message:    "Users Deleted successfully",
	}
	w.WriteHeader(http.StatusNoContent)
	json.NewEncoder(w).Encode(response)
}

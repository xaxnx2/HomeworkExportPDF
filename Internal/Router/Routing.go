package Router

import (
	"HOMEWORKAVENGINVAPI/Internal/Handler"

	"github.com/gorilla/mux"
)

type Routing struct {
	cushand *Handler.CustomersHandler
}

func NewRouting() *Routing {
	return &Routing{
		cushand: Handler.NewCustomerHandler(),
	}
}

func NewRouter() *mux.Router {

	r := mux.NewRouter()

	r.HandleFunc("/GET/customers", NewRouting().cushand.GetCustomers).Methods("GET")
	r.HandleFunc("/Get/customers/:id", NewRouting().cushand.GetCustomersByID).Methods("GET")
	r.HandleFunc("/POST/customers", NewRouting().cushand.CreateCustomer).Methods("POST")
	r.HandleFunc("/PUT/customers/:id", NewRouting().cushand.UpdateCustomer).Methods("PUT")
	r.HandleFunc("/DELETE/customers/:id", NewRouting().cushand.DeleteCustomer).Methods("DELETE")

	return r
}

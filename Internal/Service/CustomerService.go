package Service

import (
	"HOMEWORKAVENGINVAPI/Internal/Entity"
	"HOMEWORKAVENGINVAPI/Internal/Repository"
	"errors"
)

// func GetVillainAll() []entity.Villain {
// 	return Repository.GetAllVillain()
// }

type CustomersService struct {
	invRepo *Repository.CustomersRepositorySQL
}

func NewInventoryService() *CustomersService {
	return &CustomersService{
		invRepo: Repository.NewCustomersRepository(),
	}
}

func (s *CustomersService) GetCustomers() ([]Entity.Customers, error) {
	return s.invRepo.GetAll()
}

func (s *CustomersService) GetCustomersByID(id string) (*Entity.Customers, error) {

	return s.invRepo.GetCustomersByID(id)
}

func (s *CustomersService) CreateCustomer(name string, email string) error {
	if name == "" && email == "" {
		return errors.New("name and email are empty or one of the fields is missing/empty")
	}

	return s.invRepo.CreateCustomer(name, email)
}

func (s *CustomersService) UpdateCustomer(id int, name string, email string) error {
	if name == "" && email == "" && id == 0 {
		return errors.New("name, email and id are empty or one of the fields is missing/empty")
	}
	return s.invRepo.UpdateCustomer(id, name, email)
}

func (s *CustomersService) DeleteCustomer(id int) error {
	if id == 0 {
		return errors.New("id is empty")
	}
	return s.invRepo.DeleteCustomer(id)
}

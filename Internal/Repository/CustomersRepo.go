package Repository

import (
	"HOMEWORKAVENGINVAPI/Internal/Entity"

	_ "github.com/lib/pq"
)

type CustomersRepositorySQL struct {
	*BaseRepository
}

func NewCustomersRepository() *CustomersRepositorySQL {
	return &CustomersRepositorySQL{
		BaseRepository: NewBaseRepository(),
	}
}

func (r *CustomersRepositorySQL) CreateCustomer(name string, email string) error {
	query := `
	INSERT INTO customers (
		name,
		email,
		created_at,
	)
	VALUES ($1,$2,NOW())
	`
	_, err := r.db.Exec(query, name, email)
	if err != nil {
		return err
	}

	return nil
}

func (r *CustomersRepositorySQL) GetAll() ([]Entity.Customers, error) {
	query := `SELECT id,name,email FROM customers;`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var customers []Entity.Customers
	for rows.Next() {
		var c Entity.Customers
		err := rows.Scan(
			&c.ID,
			&c.Name,
			&c.Email,
		)
		if err != nil {
			return nil, err
		}
		customers = append(customers, c)
	}

	return customers, nil
}

func (r *CustomersRepositorySQL) GetCustomersByID(ID string) (*Entity.Customers, error) {
	query := `
	select 
	id,
	name,
	email 
	FROM 
	customers
	WHERE id = $1
	`
	var inv Entity.Customers
	err := r.db.QueryRow(query, ID).Scan(
		&inv.ID,
		&inv.Name,
		&inv.Email,
	)
	if err != nil {
		return nil, err
	}

	return &inv, nil
}

func (r *CustomersRepositorySQL) UpdateCustomer(id int, name string, email string) error {
	query := `
	UPDATE customers
	SET
	name = $1,
	email = $2,
	updated_at = NOW()
	WHERE id = $4
	`
	_, err := r.db.Exec(query, name, email, id)
	if err != nil {
		return err
	}

	return nil
}

func (r *CustomersRepositorySQL) DeleteCustomer(id int) error {
	query := `
	DELETE FROM customers
	WHERE id = $1
	`
	_, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}

	return nil
}

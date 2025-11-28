package models

import (
	"database/sql"
	"time"
)

type Customer struct {
	ID        int        `json:"id"`
	UserID    int        `json:"user_id"`
	Name      string     `json:"name"`
	Email     string     `json:"email"`
	Phone     string     `json:"phone"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

type CustomerRepository struct {
	db *sql.DB
}

func NewCustomerRepository(db *sql.DB) *CustomerRepository {
	return &CustomerRepository{db: db}
}

func (r *CustomerRepository) Create(userID int, name, phone string) (*Customer, error) {
	query := `INSERT INTO customers (user_id, name, phone) VALUES (?, ?, ?) RETURNING id, created_at, updated_at`
	customer := &Customer{
		UserID: userID,
		Name:   name,
		Phone:  phone,
	}
	err := r.db.QueryRow(query, userID, name, phone).Scan(&customer.ID, &customer.CreatedAt, &customer.UpdatedAt)
	return customer, err
}

func (r *CustomerRepository) FindByID(id int) (*Customer, error) {
	customer := &Customer{}
	query := `SELECT c.id, c.user_id, c.name, c.phone, c.created_at, c.updated_at, c.deleted_at, u.email
			  FROM customers c
			  JOIN users u ON c.user_id = u.id
			  WHERE c.id = ? AND c.deleted_at IS NULL`
	err := r.db.QueryRow(query, id).Scan(
		&customer.ID, &customer.UserID, &customer.Name, &customer.Phone,
		&customer.CreatedAt, &customer.UpdatedAt, &customer.DeletedAt, &customer.Email,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return customer, err
}

func (r *CustomerRepository) FindByUserID(userID int) (*Customer, error) {
	customer := &Customer{}
	query := `SELECT c.id, c.user_id, c.name, c.phone, c.created_at, c.updated_at, c.deleted_at, u.email
			  FROM customers c
			  JOIN users u ON c.user_id = u.id
			  WHERE c.user_id = ? AND c.deleted_at IS NULL`
	err := r.db.QueryRow(query, userID).Scan(
		&customer.ID, &customer.UserID, &customer.Name, &customer.Phone,
		&customer.CreatedAt, &customer.UpdatedAt, &customer.DeletedAt, &customer.Email,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return customer, err
}

func (r *CustomerRepository) List(page, limit int, search string) ([]*Customer, int, error) {
	offset := (page - 1) * limit
	var customers []*Customer
	var total int

	// Count total
	countQuery := `SELECT COUNT(*) FROM customers c
				   JOIN users u ON c.user_id = u.id
				   WHERE c.deleted_at IS NULL`
	if search != "" {
		countQuery += ` AND (c.name LIKE ? OR u.email LIKE ?)`
	}
	err := r.db.QueryRow(countQuery, "%"+search+"%", "%"+search+"%").Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get customers
	query := `SELECT c.id, c.user_id, c.name, c.phone, c.created_at, c.updated_at, c.deleted_at, u.email
			  FROM customers c
			  JOIN users u ON c.user_id = u.id
			  WHERE c.deleted_at IS NULL`
	if search != "" {
		query += ` AND (c.name LIKE ? OR u.email LIKE ?)`
	}
	query += ` ORDER BY c.created_at DESC LIMIT ? OFFSET ?`

	rows, err := r.db.Query(query, "%"+search+"%", "%"+search+"%", limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		customer := &Customer{}
		err := rows.Scan(
			&customer.ID, &customer.UserID, &customer.Name, &customer.Phone,
			&customer.CreatedAt, &customer.UpdatedAt, &customer.DeletedAt, &customer.Email,
		)
		if err != nil {
			return nil, 0, err
		}
		customers = append(customers, customer)
	}

	return customers, total, nil
}

func (r *CustomerRepository) Update(id int, name, phone string) error {
	query := `UPDATE customers SET name = ?, phone = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`
	_, err := r.db.Exec(query, name, phone, id)
	return err
}

func (r *CustomerRepository) SoftDelete(id int) error {
	query := `UPDATE customers SET deleted_at = CURRENT_TIMESTAMP WHERE id = ?`
	_, err := r.db.Exec(query, id)
	return err
}



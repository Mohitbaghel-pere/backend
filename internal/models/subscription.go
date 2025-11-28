package models

import (
	"database/sql"
	"time"
)

type Subscription struct {
	ID            int        `json:"id"`
	CustomerID    int        `json:"customer_id"`
	PackID        int        `json:"pack_id"`
	Status        string     `json:"status"`
	RequestedAt   *time.Time `json:"requested_at,omitempty"`
	ApprovedAt    *time.Time `json:"approved_at,omitempty"`
	AssignedAt    *time.Time `json:"assigned_at,omitempty"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty"`
	DeactivatedAt *time.Time `json:"deactivated_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	// Joined fields
	PackName      string  `json:"pack_name,omitempty"`
	PackSKU       string  `json:"pack_sku,omitempty"`
	Price         float64 `json:"price,omitempty"`
	ValidityMonths int    `json:"validity_months,omitempty"`
}

type SubscriptionRepository struct {
	db *sql.DB
}

func NewSubscriptionRepository(db *sql.DB) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}

func (r *SubscriptionRepository) Create(customerID, packID int, status string) (*Subscription, error) {
	query := `INSERT INTO subscriptions (customer_id, pack_id, status) 
			  VALUES (?, ?, ?) RETURNING id, created_at, updated_at`
	sub := &Subscription{
		CustomerID: customerID,
		PackID:     packID,
		Status:     status,
	}
	err := r.db.QueryRow(query, customerID, packID, status).Scan(&sub.ID, &sub.CreatedAt, &sub.UpdatedAt)
	return sub, err
}

func (r *SubscriptionRepository) FindByID(id int) (*Subscription, error) {
	sub := &Subscription{}
	query := `SELECT s.id, s.customer_id, s.pack_id, s.status, s.requested_at, s.approved_at, 
			  s.assigned_at, s.expires_at, s.deactivated_at, s.created_at, s.updated_at,
			  sp.name, sp.sku, sp.price, sp.validity_months
			  FROM subscriptions s
			  JOIN subscription_packs sp ON s.pack_id = sp.id
			  WHERE s.id = ?`
	err := r.db.QueryRow(query, id).Scan(
		&sub.ID, &sub.CustomerID, &sub.PackID, &sub.Status,
		&sub.RequestedAt, &sub.ApprovedAt, &sub.AssignedAt, &sub.ExpiresAt, &sub.DeactivatedAt,
		&sub.CreatedAt, &sub.UpdatedAt,
		&sub.PackName, &sub.PackSKU, &sub.Price, &sub.ValidityMonths,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return sub, err
}

func (r *SubscriptionRepository) FindActiveByCustomerID(customerID int) (*Subscription, error) {
	sub := &Subscription{}
	query := `SELECT s.id, s.customer_id, s.pack_id, s.status, s.requested_at, s.approved_at, 
			  s.assigned_at, s.expires_at, s.deactivated_at, s.created_at, s.updated_at,
			  sp.name, sp.sku, sp.price, sp.validity_months
			  FROM subscriptions s
			  JOIN subscription_packs sp ON s.pack_id = sp.id
			  WHERE s.customer_id = ? AND s.status = 'active' AND (s.expires_at IS NULL OR s.expires_at > datetime('now'))
			  ORDER BY s.assigned_at DESC LIMIT 1`
	err := r.db.QueryRow(query, customerID).Scan(
		&sub.ID, &sub.CustomerID, &sub.PackID, &sub.Status,
		&sub.RequestedAt, &sub.ApprovedAt, &sub.AssignedAt, &sub.ExpiresAt, &sub.DeactivatedAt,
		&sub.CreatedAt, &sub.UpdatedAt,
		&sub.PackName, &sub.PackSKU, &sub.Price, &sub.ValidityMonths,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return sub, err
}

func (r *SubscriptionRepository) FindByCustomerID(customerID int, page, limit int, sort string) ([]*Subscription, int, error) {
	offset := (page - 1) * limit
	var subscriptions []*Subscription
	var total int

	// Count total
	err := r.db.QueryRow(`SELECT COUNT(*) FROM subscriptions WHERE customer_id = ?`, customerID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get subscriptions
	orderBy := "DESC"
	if sort == "asc" {
		orderBy = "ASC"
	}
	query := `SELECT s.id, s.customer_id, s.pack_id, s.status, s.requested_at, s.approved_at, 
			  s.assigned_at, s.expires_at, s.deactivated_at, s.created_at, s.updated_at,
			  sp.name, sp.sku, sp.price, sp.validity_months
			  FROM subscriptions s
			  JOIN subscription_packs sp ON s.pack_id = sp.id
			  WHERE s.customer_id = ?
			  ORDER BY s.created_at ` + orderBy + ` LIMIT ? OFFSET ?`
	rows, err := r.db.Query(query, customerID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		sub := &Subscription{}
		err := rows.Scan(
			&sub.ID, &sub.CustomerID, &sub.PackID, &sub.Status,
			&sub.RequestedAt, &sub.ApprovedAt, &sub.AssignedAt, &sub.ExpiresAt, &sub.DeactivatedAt,
			&sub.CreatedAt, &sub.UpdatedAt,
			&sub.PackName, &sub.PackSKU, &sub.Price, &sub.ValidityMonths,
		)
		if err != nil {
			return nil, 0, err
		}
		subscriptions = append(subscriptions, sub)
	}

	return subscriptions, total, nil
}

func (r *SubscriptionRepository) List(page, limit int, status string) ([]*Subscription, int, error) {
	offset := (page - 1) * limit
	var subscriptions []*Subscription
	var total int

	// Count total
	countQuery := `SELECT COUNT(*) FROM subscriptions`
	if status != "" {
		countQuery += ` WHERE status = ?`
	}
	var err error
	if status != "" {
		err = r.db.QueryRow(countQuery, status).Scan(&total)
	} else {
		err = r.db.QueryRow(countQuery).Scan(&total)
	}
	if err != nil {
		return nil, 0, err
	}

	// Get subscriptions
	query := `SELECT s.id, s.customer_id, s.pack_id, s.status, s.requested_at, s.approved_at, 
			  s.assigned_at, s.expires_at, s.deactivated_at, s.created_at, s.updated_at,
			  sp.name, sp.sku, sp.price, sp.validity_months
			  FROM subscriptions s
			  JOIN subscription_packs sp ON s.pack_id = sp.id`
	if status != "" {
		query += ` WHERE s.status = ?`
	}
	query += ` ORDER BY s.created_at DESC LIMIT ? OFFSET ?`

	var rows *sql.Rows
	if status != "" {
		rows, err = r.db.Query(query, status, limit, offset)
	} else {
		rows, err = r.db.Query(query, limit, offset)
	}
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		sub := &Subscription{}
		err := rows.Scan(
			&sub.ID, &sub.CustomerID, &sub.PackID, &sub.Status,
			&sub.RequestedAt, &sub.ApprovedAt, &sub.AssignedAt, &sub.ExpiresAt, &sub.DeactivatedAt,
			&sub.CreatedAt, &sub.UpdatedAt,
			&sub.PackName, &sub.PackSKU, &sub.Price, &sub.ValidityMonths,
		)
		if err != nil {
			return nil, 0, err
		}
		subscriptions = append(subscriptions, sub)
	}

	return subscriptions, total, nil
}

func (r *SubscriptionRepository) Approve(id int) error {
	query := `UPDATE subscriptions SET status = 'approved', approved_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = ?`
	_, err := r.db.Exec(query, id)
	return err
}

func (r *SubscriptionRepository) Activate(id int, expiresAt time.Time) error {
	query := `UPDATE subscriptions 
			  SET status = 'active', assigned_at = CURRENT_TIMESTAMP, expires_at = ?, updated_at = CURRENT_TIMESTAMP 
			  WHERE id = ?`
	_, err := r.db.Exec(query, expiresAt, id)
	return err
}

func (r *SubscriptionRepository) Deactivate(id int) error {
	query := `UPDATE subscriptions 
			  SET status = 'inactive', deactivated_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP 
			  WHERE id = ?`
	_, err := r.db.Exec(query, id)
	return err
}

func (r *SubscriptionRepository) Delete(id int) error {
	query := `DELETE FROM subscriptions WHERE id = ?`
	_, err := r.db.Exec(query, id)
	return err
}



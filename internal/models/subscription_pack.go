package models

import (
	"database/sql"
	"time"
)

type SubscriptionPack struct {
	ID            int        `json:"id"`
	Name          string     `json:"name"`
	Description   string     `json:"description"`
	SKU           string     `json:"sku"`
	Price         float64    `json:"price"`
	ValidityMonths int       `json:"validity_months"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	DeletedAt     *time.Time `json:"deleted_at,omitempty"`
}

type SubscriptionPackRepository struct {
	db *sql.DB
}

func NewSubscriptionPackRepository(db *sql.DB) *SubscriptionPackRepository {
	return &SubscriptionPackRepository{db: db}
}

func (r *SubscriptionPackRepository) Create(name, description, sku string, price float64, validityMonths int) (*SubscriptionPack, error) {
	query := `INSERT INTO subscription_packs (name, description, sku, price, validity_months) 
			  VALUES (?, ?, ?, ?, ?) RETURNING id, created_at, updated_at`
	pack := &SubscriptionPack{
		Name:          name,
		Description:   description,
		SKU:           sku,
		Price:         price,
		ValidityMonths: validityMonths,
	}
	err := r.db.QueryRow(query, name, description, sku, price, validityMonths).Scan(
		&pack.ID, &pack.CreatedAt, &pack.UpdatedAt,
	)
	return pack, err
}

func (r *SubscriptionPackRepository) FindByID(id int) (*SubscriptionPack, error) {
	pack := &SubscriptionPack{}
	query := `SELECT id, name, description, sku, price, validity_months, created_at, updated_at, deleted_at
			  FROM subscription_packs WHERE id = ? AND deleted_at IS NULL`
	err := r.db.QueryRow(query, id).Scan(
		&pack.ID, &pack.Name, &pack.Description, &pack.SKU, &pack.Price,
		&pack.ValidityMonths, &pack.CreatedAt, &pack.UpdatedAt, &pack.DeletedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return pack, err
}

func (r *SubscriptionPackRepository) FindBySKU(sku string) (*SubscriptionPack, error) {
	pack := &SubscriptionPack{}
	query := `SELECT id, name, description, sku, price, validity_months, created_at, updated_at, deleted_at
			  FROM subscription_packs WHERE sku = ? AND deleted_at IS NULL`
	err := r.db.QueryRow(query, sku).Scan(
		&pack.ID, &pack.Name, &pack.Description, &pack.SKU, &pack.Price,
		&pack.ValidityMonths, &pack.CreatedAt, &pack.UpdatedAt, &pack.DeletedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return pack, err
}

func (r *SubscriptionPackRepository) List(page, limit int) ([]*SubscriptionPack, int, error) {
	offset := (page - 1) * limit
	var packs []*SubscriptionPack
	var total int

	// Count total
	err := r.db.QueryRow(`SELECT COUNT(*) FROM subscription_packs WHERE deleted_at IS NULL`).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get packs
	query := `SELECT id, name, description, sku, price, validity_months, created_at, updated_at, deleted_at
			  FROM subscription_packs WHERE deleted_at IS NULL
			  ORDER BY created_at DESC LIMIT ? OFFSET ?`
	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		pack := &SubscriptionPack{}
		err := rows.Scan(
			&pack.ID, &pack.Name, &pack.Description, &pack.SKU, &pack.Price,
			&pack.ValidityMonths, &pack.CreatedAt, &pack.UpdatedAt, &pack.DeletedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		packs = append(packs, pack)
	}

	return packs, total, nil
}

func (r *SubscriptionPackRepository) Update(id int, name, description, sku string, price float64, validityMonths int) error {
	query := `UPDATE subscription_packs 
			  SET name = ?, description = ?, sku = ?, price = ?, validity_months = ?, updated_at = CURRENT_TIMESTAMP
			  WHERE id = ?`
	_, err := r.db.Exec(query, name, description, sku, price, validityMonths, id)
	return err
}

func (r *SubscriptionPackRepository) SoftDelete(id int) error {
	query := `UPDATE subscription_packs SET deleted_at = CURRENT_TIMESTAMP WHERE id = ?`
	_, err := r.db.Exec(query, id)
	return err
}



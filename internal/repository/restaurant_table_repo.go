package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"restobill/internal/db"
	"restobill/internal/domain"
	"restobill/internal/errs"
	"restobill/internal/logger"
)

// tableSelect reads a table together with its derived status.
// Status is calculated from the table's orders, see docs/business-rules.md.
const tableSelect = `
	SELECT t.id, t.number, t.capacity, t.is_reserved, t.is_disabled,
		CASE
			WHEN t.is_disabled THEN 'disabled'
			WHEN EXISTS (SELECT 1 FROM orders o WHERE o.table_id = t.id AND o.status IN ('open', 'served')) THEN 'occupied'
			WHEN EXISTS (SELECT 1 FROM orders o WHERE o.table_id = t.id AND o.status = 'billed') THEN 'billing'
			WHEN t.is_reserved THEN 'reserved'
			ELSE 'available'
		END AS status,
		t.created_at
	FROM restaurant_tables t`

// tableScanner is satisfied by both pgx.Row and pgx.Rows
type tableScanner interface {
	Scan(dest ...any) error
}

func scanTable(s tableScanner) (domain.RestaurantTable, error) {
	var t domain.RestaurantTable
	err := s.Scan(&t.ID, &t.Number, &t.Capacity, &t.IsReserved, &t.IsDisabled, &t.Status, &t.CreatedAt)
	return t, err
}

// restaurantTableRepo implements RestaurantTableRepository using PostgreSQL
type restaurantTableRepo struct {
	pool *pgxpool.Pool
}

// NewRestaurantTableRepository creates a new RestaurantTableRepository instance
func NewRestaurantTableRepository(pool *pgxpool.Pool) RestaurantTableRepository {
	return &restaurantTableRepo{pool: pool}
}

// Create inserts a new restaurant table into the database
func (r *restaurantTableRepo) Create(ctx context.Context, table *domain.RestaurantTable) (*domain.RestaurantTable, *errs.AppError) {
	query := `INSERT INTO restaurant_tables (number, capacity) VALUES ($1, $2) RETURNING id`

	var id string
	if err := r.pool.QueryRow(ctx, query, table.Number, table.Capacity).Scan(&id); err != nil {
		if pgErr := db.AsPgError(err); pgErr != nil {
			if db.IsUniqueViolation(pgErr) {
				return nil, errs.NewConflictError("table with this number already exists")
			}
		}
		logger.ErrorF("failed to create restaurant table: %v", err)
		return nil, errs.NewInternalServerError("failed to create restaurant table")
	}

	return r.GetByID(ctx, id)
}

// GetAll retrieves all restaurant tables ordered by number
func (r *restaurantTableRepo) GetAll(ctx context.Context) ([]domain.RestaurantTable, *errs.AppError) {
	rows, err := r.pool.Query(ctx, tableSelect+` ORDER BY t.number ASC`)
	if err != nil {
		logger.ErrorF("failed to get restaurant tables: %v", err)
		return nil, errs.NewInternalServerError("failed to get restaurant tables")
	}
	defer rows.Close()

	var tables []domain.RestaurantTable
	for rows.Next() {
		t, err := scanTable(rows)
		if err != nil {
			logger.ErrorF("failed to scan restaurant table: %v", err)
			return nil, errs.NewInternalServerError("failed to scan restaurant table")
		}
		tables = append(tables, t)
	}

	return tables, nil
}

// GetByID retrieves a single restaurant table by its ID
func (r *restaurantTableRepo) GetByID(ctx context.Context, id string) (*domain.RestaurantTable, *errs.AppError) {
	t, err := scanTable(r.pool.QueryRow(ctx, tableSelect+` WHERE t.id = $1`, id))
	if err != nil {
		logger.ErrorF("failed to get restaurant table by id: %v", err)
		return nil, errs.NewNotFoundError("table not found")
	}

	return &t, nil
}

// Update modifies the number and capacity of a restaurant table
func (r *restaurantTableRepo) Update(ctx context.Context, table *domain.RestaurantTable) (*domain.RestaurantTable, *errs.AppError) {
	query := `UPDATE restaurant_tables SET number = $1, capacity = $2 WHERE id = $3 RETURNING id`

	var id string
	if err := r.pool.QueryRow(ctx, query, table.Number, table.Capacity, table.ID).Scan(&id); err != nil {
		if pgErr := db.AsPgError(err); pgErr != nil {
			if db.IsUniqueViolation(pgErr) {
				return nil, errs.NewConflictError("table with this number already exists")
			}
		}
		logger.ErrorF("failed to update restaurant table: %v", err)
		return nil, errs.NewNotFoundError("table not found")
	}

	return r.GetByID(ctx, id)
}

// UpdateFlags sets the reserved and/or disabled flags. A nil value leaves that flag unchanged.
func (r *restaurantTableRepo) UpdateFlags(ctx context.Context, id string, reserved *bool, disabled *bool) (*domain.RestaurantTable, *errs.AppError) {
	query := `
		UPDATE restaurant_tables
		SET is_reserved = COALESCE($1, is_reserved), is_disabled = COALESCE($2, is_disabled)
		WHERE id = $3
		RETURNING id`

	var updatedID string
	if err := r.pool.QueryRow(ctx, query, reserved, disabled, id).Scan(&updatedID); err != nil {
		logger.ErrorF("failed to update table flags: %v", err)
		return nil, errs.NewNotFoundError("table not found")
	}

	return r.GetByID(ctx, updatedID)
}

// Delete removes a restaurant table by its ID
func (r *restaurantTableRepo) Delete(ctx context.Context, id string) *errs.AppError {
	query := `DELETE FROM restaurant_tables WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		if pgErr := db.AsPgError(err); pgErr != nil {
			if db.IsForeignKeyViolation(pgErr) {
				return errs.NewConflictError("cannot delete table: orders still linked to this table")
			}
		}
		logger.ErrorF("failed to delete restaurant table: %v", err)
		return errs.NewInternalServerError("failed to delete restaurant table")
	}

	if result.RowsAffected() == 0 {
		return errs.NewNotFoundError("table not found")
	}

	return nil
}

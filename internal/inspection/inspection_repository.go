package inspection

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

type InspectionRepository interface {
	Create(ctx context.Context, vehicleID int64) (Inspection, error)
	GetAll(ctx context.Context) ([]Inspection, error)
	GetByID(ctx context.Context, id int64) (Inspection, error)
	UpdateChecks(ctx context.Context, id int64, checks InspectionChecks) (Inspection, error)
	Complete(ctx context.Context, id int64) (Inspection, error)
}

type PostgresInspectionRepository struct {
	db *sql.DB
}

func NewInspectionRepository(db *sql.DB) *PostgresInspectionRepository {
	return &PostgresInspectionRepository{db: db}
}

const inspectionFields = `
	id, vehicle_id, brakes_ok, steering_ok, lights_ok,
	tires_ok, wipers_ok, status, created_at, completed_at
`

type inspectionScanner interface {
	Scan(dest ...any) error
}

func scanInspection(row inspectionScanner) (Inspection, error) {
	var item Inspection

	err := row.Scan(
		&item.ID,
		&item.VehicleID,
		&item.BrakesOK,
		&item.SteeringOK,
		&item.LightsOK,
		&item.TiresOK,
		&item.WipersOK,
		&item.Status,
		&item.CreatedAt,
		&item.CompletedAt,
	)

	return item, err
}

func (r *PostgresInspectionRepository) Create(
	ctx context.Context,
	vehicleID int64,
) (Inspection, error) {
	query := `
		INSERT INTO inspections (vehicle_id)
		VALUES ($1)
		RETURNING ` + inspectionFields

	item, err := scanInspection(
		r.db.QueryRowContext(ctx, query, vehicleID),
	)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return Inspection{}, ErrVehicleNotFound
	}

	return item, err
}

func (r *PostgresInspectionRepository) GetAll(
	ctx context.Context,
) ([]Inspection, error) {
	query := `
		SELECT ` + inspectionFields + `
		FROM inspections
		ORDER BY id
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Inspection, 0)

	for rows.Next() {
		item, err := scanInspection(rows)
		if err != nil {
			return nil, err
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

func (r *PostgresInspectionRepository) GetByID(
	ctx context.Context,
	id int64,
) (Inspection, error) {
	query := `
		SELECT ` + inspectionFields + `
		FROM inspections
		WHERE id = $1
	`

	item, err := scanInspection(
		r.db.QueryRowContext(ctx, query, id),
	)

	if errors.Is(err, sql.ErrNoRows) {
		return Inspection{}, ErrInspectionNotFound
	}

	return item, err
}

func (r *PostgresInspectionRepository) UpdateChecks(
	ctx context.Context,
	id int64,
	checks InspectionChecks,
) (Inspection, error) {
	query := `
		UPDATE inspections
		SET brakes_ok = $1,
			steering_ok = $2,
			lights_ok = $3,
			tires_ok = $4,
			wipers_ok = $5
		WHERE id = $6 AND status = 'draft'
		RETURNING ` + inspectionFields

	item, err := scanInspection(
		r.db.QueryRowContext(
			ctx,
			query,
			checks.BrakesOK,
			checks.SteeringOK,
			checks.LightsOK,
			checks.TiresOK,
			checks.WipersOK,
			id,
		),
	)

	if errors.Is(err, sql.ErrNoRows) {
		return Inspection{}, ErrInspectionConflict
	}

	return item, err
}

func (r *PostgresInspectionRepository) Complete(
	ctx context.Context,
	id int64,
) (Inspection, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Inspection{}, err
	}
	defer tx.Rollback()

	query := `
		UPDATE inspections
		SET status = 'completed',
		    completed_at = NOW()
		WHERE id = $1
		  AND status = 'draft'
		  AND brakes_ok IS NOT NULL
		  AND steering_ok IS NOT NULL
		  AND lights_ok IS NOT NULL
		  AND tires_ok IS NOT NULL
		  AND wipers_ok IS NOT NULL
		RETURNING ` + inspectionFields

	item, err := scanInspection(
		tx.QueryRowContext(ctx, query, id),
	)

	if errors.Is(err, sql.ErrNoRows) {
		return Inspection{}, ErrInspectionConflict
	}

	if err != nil {
		return Inspection{}, err
	}

	_, err = tx.ExecContext(
		ctx,
		`INSERT INTO inspection_outbox (inspection_id)
		 VALUES ($1)`,
		item.ID,
	)

	if err != nil {
		return Inspection{}, err
	}

	if err := tx.Commit(); err != nil {
		return Inspection{}, err
	}

	return item, nil
}

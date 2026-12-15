package inspection

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

type VehicleRepository interface {
	Create(ctx context.Context, vehicle *Vehicle) error
	GetAll(ctx context.Context) ([]Vehicle, error)
	GetByID(ctx context.Context, id int64) (Vehicle, error)
}

type PostgresVehicleRepository struct {
	db *sql.DB
}

func NewVehicleRepository(db *sql.DB) *PostgresVehicleRepository {
	return &PostgresVehicleRepository{db: db}
}

func (r *PostgresVehicleRepository) Create(
	ctx context.Context,
	vehicle *Vehicle,
) error {
	query := `
		INSERT INTO vehicles (vin, plate_number, brand, model)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		vehicle.VIN,
		vehicle.PlateNumber,
		vehicle.Brand,
		vehicle.Model,
	).Scan(&vehicle.ID)

	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrDuplicateVIN
	}

	return err
}

func (r *PostgresVehicleRepository) GetAll(
	ctx context.Context,
) ([]Vehicle, error) {
	query := `
		SELECT id, vin, plate_number, brand, model
		FROM vehicles
		ORDER BY id
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	vehicles := make([]Vehicle, 0)

	for rows.Next() {
		var vehicle Vehicle

		err := rows.Scan(
			&vehicle.ID,
			&vehicle.VIN,
			&vehicle.PlateNumber,
			&vehicle.Brand,
			&vehicle.Model,
		)

		if err != nil {
			return nil, err
		}

		vehicles = append(vehicles, vehicle)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return vehicles, nil
}

func (r *PostgresVehicleRepository) GetByID(
	ctx context.Context,
	id int64,
) (Vehicle, error) {
	var vehicle Vehicle

	query := `
		SELECT id, vin, plate_number, brand, model
		FROM vehicles
		WHERE id = $1
	`

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&vehicle.ID,
		&vehicle.VIN,
		&vehicle.PlateNumber,
		&vehicle.Brand,
		&vehicle.Model,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return Vehicle{}, ErrVehicleNotFound
	}

	return vehicle, err
}

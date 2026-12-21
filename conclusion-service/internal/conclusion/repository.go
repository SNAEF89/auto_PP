package conclusion

import (
	"context"
	"database/sql"
	"errors"
)

type ConclusionRepository interface {
	Create(ctx context.Context, item Conclusion) (Conclusion, error)
	GetAll(ctx context.Context) ([]Conclusion, error)
	GetByInspectionID(ctx context.Context, id int64) (Conclusion, error)
}

type PostgresConclusionRepository struct {
	db *sql.DB
}

func NewConclusionRepository(db *sql.DB) *PostgresConclusionRepository {
	return &PostgresConclusionRepository{db: db}
}

func (r *PostgresConclusionRepository) Create(
	ctx context.Context,
	item Conclusion,
) (Conclusion, error) {
	query := `
		INSERT INTO conclusions (inspection_id, passed, comment)
		VALUES ($1, $2, $3)
		ON CONFLICT (inspection_id) DO NOTHING
		RETURNING id, created_at
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		item.InspectionID,
		item.Passed,
		item.Comment,
	).Scan(&item.ID, &item.CreatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return r.GetByInspectionID(ctx, item.InspectionID)
	}

	return item, err
}

func (r *PostgresConclusionRepository) GetAll(
	ctx context.Context,
) ([]Conclusion, error) {
	query := `
		SELECT id, inspection_id, passed, comment, created_at
		FROM conclusions
		ORDER BY id
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Conclusion, 0)

	for rows.Next() {
		var item Conclusion

		err := rows.Scan(
			&item.ID,
			&item.InspectionID,
			&item.Passed,
			&item.Comment,
			&item.CreatedAt,
		)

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

func (r *PostgresConclusionRepository) GetByInspectionID(
	ctx context.Context,
	id int64,
) (Conclusion, error) {
	var item Conclusion

	query := `
		SELECT id, inspection_id, passed, comment, created_at
		FROM conclusions
		WHERE inspection_id = $1
	`

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&item.ID,
		&item.InspectionID,
		&item.Passed,
		&item.Comment,
		&item.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return Conclusion{}, ErrConclusionNotFound
	}

	return item, err
}

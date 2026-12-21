package inspection

import "context"

type OutboxRepository interface {
	NextPending(ctx context.Context) (int64, error)
	MarkPublished(ctx context.Context, id int64) error
}

func (r *PostgresInspectionRepository) NextPending(
	ctx context.Context,
) (int64, error) {
	var id int64

	query := `
		SELECT inspection_id
		FROM inspection_outbox
		WHERE published_at IS NULL
		ORDER BY created_at, inspection_id
		LIMIT 1
	`

	err := r.db.QueryRowContext(ctx, query).Scan(&id)

	return id, err
}

func (r *PostgresInspectionRepository) MarkPublished(
	ctx context.Context,
	id int64,
) error {
	query := `
		UPDATE inspection_outbox
		SET published_at = NOW()
		WHERE inspection_id = $1
		  AND published_at IS NULL
	`

	_, err := r.db.ExecContext(ctx, query, id)

	return err
}

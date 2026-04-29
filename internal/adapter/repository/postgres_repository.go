package repository

import (
	"database/sql"
	"errors"

	port "dift_userinfo_go/user-incentive-history-service/internal/interface"
	"dift_userinfo_go/user-incentive-history-service/internal/model"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) port.IncentiveRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Insert(e model.UserIncentiveEvent) error {
	query := `
	INSERT INTO user_incentive_events (
		id, user_id, type, source, points, reference_id, metadata, occurred_at, created_at
	) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
	ON CONFLICT (id) DO NOTHING
	`
	_, err := r.db.Exec(
		query,
		e.ID,
		e.UserID,
		string(e.Type),
		e.Source,
		e.Points,
		e.ReferenceID,
		e.Metadata,
		e.OccurredAt,
		e.CreatedAt,
	)
	return err
}

func (r *PostgresRepository) GetByUser(userID string, limit int) ([]model.UserIncentiveEvent, error) {
	rows, err := r.db.Query(`
	SELECT id, user_id, type, source, points, reference_id, metadata, occurred_at, created_at
	FROM user_incentive_events
	WHERE user_id=$1
	ORDER BY occurred_at DESC
	LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []model.UserIncentiveEvent
	for rows.Next() {
		var e model.UserIncentiveEvent
		var t string
		if err := rows.Scan(
			&e.ID, &e.UserID, &t, &e.Source, &e.Points, &e.ReferenceID, &e.Metadata, &e.OccurredAt, &e.CreatedAt,
		); err != nil {
			return nil, err
		}
		e.Type = model.IncentiveType(t)
		events = append(events, e)
	}

	if len(events) == 0 {
		return nil, errors.New("not found")
	}
	return events, nil
}

package store

import "context"

type StatusCounts struct {
	Total    int            `json:"total"`
	ByStatus map[string]int `json:"by_status"`
}

func (s *Store) CountTasksByStatus(ctx context.Context) (StatusCounts, error) {
	return s.countByStatus(ctx, `SELECT status, COUNT(*) FROM task_instances GROUP BY status`)
}

func (s *Store) CountJobsByStatus(ctx context.Context) (StatusCounts, error) {
	return s.countByStatus(ctx, `SELECT status, COUNT(*) FROM jobs GROUP BY status`)
}

func (s *Store) countByStatus(ctx context.Context, query string) (StatusCounts, error) {
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return StatusCounts{}, err
	}
	defer rows.Close()
	counts := StatusCounts{ByStatus: map[string]int{}}
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return StatusCounts{}, err
		}
		counts.ByStatus[status] = count
		counts.Total += count
	}
	return counts, rows.Err()
}

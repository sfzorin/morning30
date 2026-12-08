package db

import "context"

// WeightEntry is a weight the person entered and the day they entered it.
type WeightEntry struct {
	On string `json:"on"` // YYYY-MM-DD
	Kg int    `json:"kg"`
}

// LogWeight keeps the day's weight; a second one the same day replaces it.
func (d *DB) LogWeight(ctx context.Context, userID int64, e WeightEntry) error {
	_, err := d.sql.ExecContext(ctx, `INSERT INTO weight_log (user_id, measured_on, kg) VALUES (?, ?, ?)
		ON CONFLICT (user_id, measured_on) DO UPDATE SET kg = excluded.kg`, userID, e.On, e.Kg)
	return err
}

// WeightLog returns every logged weight, oldest first.
func (d *DB) WeightLog(ctx context.Context, userID int64) ([]WeightEntry, error) {
	rows, err := d.sql.QueryContext(ctx, `SELECT measured_on, kg FROM weight_log WHERE user_id = ? ORDER BY measured_on`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []WeightEntry{}
	for rows.Next() {
		var e WeightEntry
		if err := rows.Scan(&e.On, &e.Kg); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

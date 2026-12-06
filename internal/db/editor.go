package db

// SaveEditorDraft updates the program that was opened. A newer edit or a
// switch (including switching away and back) leaves the other version intact.
// Workout progress and changes to difficulty are independent of this draft.
func (d *DB) SaveEditorDraft(userID int64, base ActiveProgramRevision, source, name, next string) (ActiveProgramRevision, bool, error) {
	tx, err := d.sql.Begin()
	if err != nil {
		return base, false, err
	}
	defer tx.Rollback()
	result, err := tx.Exec(`UPDATE users SET program_json = ?, active_program = 'custom'
		WHERE id = ? AND current_selected = ? AND program_json = ? AND program_epoch = ?
		AND active_program = ? AND custom_exercises = ?`,
		next, userID, base.ID, base.Program, base.Epoch, base.ActiveKey, base.CustomExercises)
	if err != nil {
		return base, false, err
	}
	matched, err := result.RowsAffected()
	if err != nil || matched != 1 {
		return base, false, err
	}
	if base.ID == 0 {
		// A first edit turns the plain program into a selected program, carrying
		// over the active slot exactly as it is at the moment of saving.
		err = tx.QueryRow(`INSERT INTO selected_programs (user_id, source, name, program_json,
			position, added_at, level, rounds, rest_warmup, rest_main, rest_cooldown)
			SELECT id, ?, ?, ?, position, strftime('%Y-%m-%dT%H:%M:%SZ','now'),
				level, main_rounds, rest_warmup, rest_seconds, rest_cooldown FROM users WHERE id = ?
			RETURNING id`, source, name, next, userID).Scan(&base.ID)
		if err == nil {
			_, err = tx.Exec(`UPDATE users SET current_selected = ? WHERE id = ?`, base.ID, userID)
		}
		base.Source = source
	} else {
		_, err = tx.Exec(`UPDATE selected_programs SET program_json = ?, name = ? WHERE user_id = ? AND id = ?`,
			next, name, userID, base.ID)
	}
	if err != nil {
		return base, false, err
	}
	if err := tx.Commit(); err != nil {
		return base, false, err
	}
	base.Program, base.ActiveKey = next, "custom"
	return base, true, nil
}

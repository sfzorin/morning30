package db

// ProgramPreviewSlot contains the user's effective settings for a catalog
// course before it is selected. An unsaved course starts at level 0, with two
// main rounds and the active rest settings, just as SwitchSelected would.
type ProgramPreviewSlot struct {
	SelectedID                         int64
	Program                            string
	Position, Level, Rounds            int
	WarmupRest, MainRest, CooldownRest int
}

func (d *DB) PreviewSlot(userID int64, source string) (ProgramPreviewSlot, error) {
	var saved, live ProgramPreviewSlot
	var currentID int64
	var currentKey string
	err := d.sql.QueryRow(`SELECT u.current_selected, u.active_program, u.program_json, u.position,
		u.level, u.main_rounds, u.rest_warmup, u.rest_seconds, u.rest_cooldown,
		COALESCE(p.id,0), COALESCE(p.program_json,''), COALESCE(p.position,0),
		COALESCE(p.level,0), COALESCE(p.rounds,2), COALESCE(p.rest_warmup,u.rest_warmup),
		COALESCE(p.rest_main,u.rest_seconds), COALESCE(p.rest_cooldown,u.rest_cooldown)
		FROM users u LEFT JOIN selected_programs p ON p.user_id=u.id AND p.source=?
		WHERE u.id=? ORDER BY p.id LIMIT 1`, source, userID).Scan(
		&currentID, &currentKey, &live.Program, &live.Position, &live.Level, &live.Rounds,
		&live.WarmupRest, &live.MainRest, &live.CooldownRest, &saved.SelectedID, &saved.Program,
		&saved.Position, &saved.Level, &saved.Rounds, &saved.WarmupRest, &saved.MainRest, &saved.CooldownRest)
	if err != nil {
		return ProgramPreviewSlot{}, err
	}
	if currentID != 0 && currentID == saved.SelectedID {
		live.SelectedID = currentID
		return live, nil
	}
	// Selecting the plain morning course after the first session adopts its
	// current slot before searching for a saved copy.
	if currentID == 0 && saved.SelectedID == 0 && live.Position > 0 && currentKey == source {
		return live, nil
	}
	return saved, nil
}

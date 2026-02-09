package quota

const (
	// CREATE_TABLE_DAILY_QUOTA creates the daily_quota tracking table
	CREATE_TABLE_DAILY_QUOTA = `
		CREATE TABLE IF NOT EXISTS daily_quota (
			key_id TEXT NOT NULL,
			date TEXT NOT NULL,
			used INTEGER DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (key_id, date)
		)
	`

	// INCREMENT_DAILY_QUOTA increments the used quota for a key on the current date
	// Uses INSERT ON CONFLICT to upsert: insert new row or increment existing
	INCREMENT_DAILY_QUOTA = `
		INSERT INTO daily_quota (key_id, date, used, created_at)
		VALUES (?, date('now'), 1, CURRENT_TIMESTAMP)
		ON CONFLICT(key_id, date) DO UPDATE SET used = used + 1
	`

	// GET_DAILY_QUOTA_USED returns the used quota for a key on the current date
	GET_DAILY_QUOTA_USED = `
		SELECT COALESCE(used, 0) FROM daily_quota
		WHERE key_id = ? AND date = date('now')
	`

	// RESET_DAILY_QUOTA resets all quotas for a new day (optional cleanup)
	RESET_DAILY_QUOTA = `
		DELETE FROM daily_quota WHERE date < date('now', '-7 days')
	`
)

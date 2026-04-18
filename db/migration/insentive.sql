CREATE TABLE user_incentive_events (
	id TEXT PRIMARY KEY,
	user_id TEXT NOT NULL,
	type TEXT NOT NULL,
	source TEXT NOT NULL,
	points INT NOT NULL,
	reference_id TEXT,
	metadata JSONB,
	occurred_at TIMESTAMP NOT NULL,
	created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_user_incentive_user_time
ON user_incentive_events(user_id, occurred_at DESC);

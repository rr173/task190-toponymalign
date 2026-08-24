package store

// migrations 是建表语句集合，按顺序执行（幂等：IF NOT EXISTS）。
var migrations = []string{
	`CREATE TABLE IF NOT EXISTS map_entries (
		id TEXT PRIMARY KEY,
		fingerprint TEXT NOT NULL UNIQUE,
		raw_name TEXT NOT NULL,
		map_source TEXT NOT NULL,
		grid_cell TEXT NOT NULL DEFAULT '',
		era_label TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL,
		ambiguity_note TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS map_entry_transcripts (
		entry_id TEXT NOT NULL,
		transcript TEXT NOT NULL,
		PRIMARY KEY (entry_id, transcript),
		FOREIGN KEY (entry_id) REFERENCES map_entries(id)
	)`,
	`CREATE TABLE IF NOT EXISTS admin_levels (
		id TEXT PRIMARY KEY,
		entry_id TEXT NOT NULL,
		level INTEGER NOT NULL,
		unit_name TEXT NOT NULL,
		unit_kind TEXT NOT NULL DEFAULT '',
		era_label TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL,
		FOREIGN KEY (entry_id) REFERENCES map_entries(id)
	)`,
	`CREATE TABLE IF NOT EXISTS adjacency_clues (
		id TEXT PRIMARY KEY,
		entry_id TEXT NOT NULL,
		neighbor TEXT NOT NULL,
		direction TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL,
		FOREIGN KEY (entry_id) REFERENCES map_entries(id)
	)`,
	`CREATE TABLE IF NOT EXISTS modern_places (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL UNIQUE,
		latitude REAL NOT NULL DEFAULT 0,
		longitude REAL NOT NULL DEFAULT 0,
		level INTEGER NOT NULL DEFAULT 0,
		unit_kind TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL,
		merged_into_id TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS place_aliases (
		place_id TEXT NOT NULL,
		alias TEXT NOT NULL,
		PRIMARY KEY (place_id, alias),
		FOREIGN KEY (place_id) REFERENCES modern_places(id)
	)`,
	`CREATE TABLE IF NOT EXISTS place_adjacencies (
		id TEXT PRIMARY KEY,
		place_id TEXT NOT NULL,
		neighbor_id TEXT NOT NULL,
		direction TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL,
		FOREIGN KEY (place_id) REFERENCES modern_places(id),
		FOREIGN KEY (neighbor_id) REFERENCES modern_places(id),
		UNIQUE (place_id, neighbor_id)
	)`,
	`CREATE TABLE IF NOT EXISTS align_candidates (
		id TEXT PRIMARY KEY,
		entry_id TEXT NOT NULL,
		place_id TEXT NOT NULL,
		status TEXT NOT NULL,
		name_score REAL NOT NULL DEFAULT 0,
		hierarchy_score REAL NOT NULL DEFAULT 0,
		adjacency_score REAL NOT NULL DEFAULT 0,
		total_score REAL NOT NULL DEFAULT 0,
		evidence TEXT NOT NULL DEFAULT '[]',
		score_breakdown TEXT NOT NULL DEFAULT '{}',
		created_at TEXT NOT NULL,
		reviewed_at TEXT NOT NULL DEFAULT '',
		FOREIGN KEY (entry_id) REFERENCES map_entries(id),
		FOREIGN KEY (place_id) REFERENCES modern_places(id)
	)`,
	// 一个地图条目最多一个已接受候选（部分唯一索引）
	`CREATE UNIQUE INDEX IF NOT EXISTS ux_cand_one_accepted
		ON align_candidates(entry_id) WHERE status = '已接受'`,
	// 候选生成是增量操作：一个（条目,地点）配对在表中最多存在一行，
	// 无论其状态如何。被拒绝的配对不会因重新生成而留下第二条相同记录。
	`CREATE UNIQUE INDEX IF NOT EXISTS ux_cand_entry_place
		ON align_candidates(entry_id, place_id)`,
	`CREATE TABLE IF NOT EXISTS review_decisions (
		id TEXT PRIMARY KEY,
		candidate_id TEXT NOT NULL,
		entry_id TEXT NOT NULL,
		place_id TEXT NOT NULL,
		reviewer TEXT NOT NULL,
		verdict TEXT NOT NULL,
		note TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL,
		FOREIGN KEY (candidate_id) REFERENCES align_candidates(id)
	)`,
	`CREATE TABLE IF NOT EXISTS disputes (
		id TEXT PRIMARY KEY,
		candidate_id TEXT NOT NULL,
		entry_id TEXT NOT NULL,
		place_id TEXT NOT NULL,
		reviewer_a TEXT NOT NULL,
		verdict_a TEXT NOT NULL,
		reviewer_b TEXT NOT NULL,
		verdict_b TEXT NOT NULL,
		status TEXT NOT NULL,
		resolution TEXT NOT NULL DEFAULT '',
		resolved_by TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL,
		resolved_at TEXT NOT NULL DEFAULT '',
		FOREIGN KEY (candidate_id) REFERENCES align_candidates(id)
	)`,
	`CREATE TABLE IF NOT EXISTS map_indexes (
		id TEXT PRIMARY KEY,
		version INTEGER NOT NULL,
		title TEXT NOT NULL,
		status TEXT NOT NULL,
		directory_era TEXT NOT NULL DEFAULT '',
		base_index_id TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL,
		published_at TEXT NOT NULL DEFAULT '',
		UNIQUE (version)
	)`,
	`CREATE TABLE IF NOT EXISTS index_entries (
		id TEXT PRIMARY KEY,
		index_id TEXT NOT NULL,
		entry_id TEXT NOT NULL,
		entry_name TEXT NOT NULL,
		place_id TEXT NOT NULL,
		place_name TEXT NOT NULL,
		candidate_id TEXT NOT NULL,
		accepted_at TEXT NOT NULL,
		FOREIGN KEY (index_id) REFERENCES map_indexes(id),
		UNIQUE (index_id, entry_id)
	)`,
}

package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"task190-toponymalign/internal/model"
)

// MapEntryStore 负责地图条目及其层级/邻接证据的读写。
type MapEntryStore struct {
	db *sql.DB
}

// NewMapEntryStore 构造条目仓库。
func NewMapEntryStore(db *sql.DB) *MapEntryStore {
	return &MapEntryStore{db: db}
}

// InsertEntry 幂等插入条目：指纹相同则返回已存在标记。
// 返回 (是否已存在, 错误)。
func (m *MapEntryStore) InsertEntry(e *model.MapEntry) (bool, error) {
	var cnt int
	if err := m.db.QueryRow(
		`SELECT COUNT(1) FROM map_entries WHERE fingerprint = ?`, e.Fingerprint,
	).Scan(&cnt); err != nil {
		return false, err
	}
	if cnt > 0 {
		return true, nil
	}
	_, err := m.db.Exec(
		`INSERT INTO map_entries (id, fingerprint, raw_name, map_source, grid_cell, era_label, status, ambiguity_note, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		e.ID, e.Fingerprint, e.RawName, e.MapSource, e.GridCell, e.EraLabel,
		e.Status, e.AmbiguityNote, e.CreatedAt, e.UpdatedAt,
	)
	return false, err
}

// UpdateEntry 更新条目基础字段（不含状态机转移，转移见 SetStatus）。
func (m *MapEntryStore) UpdateEntry(e *model.MapEntry) error {
	_, err := m.db.Exec(
		`UPDATE map_entries SET raw_name=?, map_source=?, grid_cell=?, era_label=?, ambiguity_note=?, updated_at=? WHERE id=?`,
		e.RawName, e.MapSource, e.GridCell, e.EraLabel, e.AmbiguityNote, e.UpdatedAt, e.ID,
	)
	return err
}

// SetStatus 原子转移条目状态，返回影响行数（0 表示不存在）。
func (m *MapEntryStore) SetStatus(id, status, updatedAt string) (int64, error) {
	res, err := m.db.Exec(`UPDATE map_entries SET status=?, updated_at=? WHERE id=?`, status, updatedAt, id)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// GetEntry 按 ID 读取条目。
func (m *MapEntryStore) GetEntry(id string) (*model.MapEntry, error) {
	var e model.MapEntry
	err := m.db.QueryRow(
		`SELECT id, fingerprint, raw_name, map_source, grid_cell, era_label, status, ambiguity_note, created_at, updated_at
		 FROM map_entries WHERE id=?`, id,
	).Scan(&e.ID, &e.Fingerprint, &e.RawName, &e.MapSource, &e.GridCell, &e.EraLabel,
		&e.Status, &e.AmbiguityNote, &e.CreatedAt, &e.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.NotFoundf("地图条目 %s 不存在", id)
	}
	if err != nil {
		return nil, err
	}
	return &e, nil
}

// GetEntryByFingerprint 按幂等指纹读取已存在条目。
func (m *MapEntryStore) GetEntryByFingerprint(fingerprint string) (*model.MapEntry, error) {
	var e model.MapEntry
	err := m.db.QueryRow(
		`SELECT id, fingerprint, raw_name, map_source, grid_cell, era_label, status, ambiguity_note, created_at, updated_at
		 FROM map_entries WHERE fingerprint=? AND status='待转写'`, fingerprint,
	).Scan(&e.ID, &e.Fingerprint, &e.RawName, &e.MapSource, &e.GridCell, &e.EraLabel,
		&e.Status, &e.AmbiguityNote, &e.CreatedAt, &e.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.NotFoundf("指纹 %s 对应的地图条目不存在", fingerprint)
	}
	if err != nil {
		return nil, err
	}
	return &e, nil
}

// ListEntries 按状态过滤列出条目，status 为空表示全部。
func (m *MapEntryStore) ListEntries(status string, limit int) ([]model.MapEntry, error) {
	q := `SELECT id, fingerprint, raw_name, map_source, grid_cell, era_label, status, ambiguity_note, created_at, updated_at
	      FROM map_entries`
	args := []any{}
	if status != "" {
		q += ` WHERE status=?`
		args = append(args, status)
	}
	q += ` ORDER BY created_at DESC LIMIT ?`
	args = append(args, limit)
	rows, err := m.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.MapEntry{}
	for rows.Next() {
		var e model.MapEntry
		if err := rows.Scan(&e.ID, &e.Fingerprint, &e.RawName, &e.MapSource, &e.GridCell,
			&e.EraLabel, &e.Status, &e.AmbiguityNote, &e.CreatedAt, &e.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// GetTranscripts 读取条目的转写列表。
func (m *MapEntryStore) GetTranscripts(entryID string) ([]string, error) {
	rows, err := m.db.Query(`SELECT transcript FROM map_entry_transcripts WHERE entry_id=? ORDER BY rowid`, entryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// AddTranscript 追加一条转写（忽略重复）。
func (m *MapEntryStore) AddTranscript(entryID, transcript string) error {
	_, err := m.db.Exec(
		`INSERT OR IGNORE INTO map_entry_transcripts (entry_id, transcript) VALUES (?, ?)`,
		entryID, transcript,
	)
	return err
}

// AddAdminLevel 写入一条行政层级证据。
func (m *MapEntryStore) AddAdminLevel(a *model.AdminLevel) error {
	_, err := m.db.Exec(
		`INSERT INTO admin_levels (id, entry_id, level, unit_name, unit_kind, era_label, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		a.ID, a.EntryID, a.Level, a.UnitName, a.UnitKind, a.EraLabel, a.CreatedAt,
	)
	return err
}

// GetAdminLevels 读取条目的层级证据（按 level 升序）。
func (m *MapEntryStore) GetAdminLevels(entryID string) ([]model.AdminLevel, error) {
	rows, err := m.db.Query(
		`SELECT id, entry_id, level, unit_name, unit_kind, era_label, created_at
		 FROM admin_levels WHERE entry_id=? ORDER BY level ASC`, entryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.AdminLevel{}
	for rows.Next() {
		var a model.AdminLevel
		if err := rows.Scan(&a.ID, &a.EntryID, &a.Level, &a.UnitName, &a.UnitKind, &a.EraLabel, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// AddClue 写入一条邻接线索。
func (m *MapEntryStore) AddClue(c *model.AdjacencyClue) error {
	_, err := m.db.Exec(
		`INSERT INTO adjacency_clues (id, entry_id, neighbor, direction, created_at)
		 VALUES (?, ?, ?, ?, ?)`,
		c.ID, c.EntryID, c.Neighbor, c.Direction, c.CreatedAt,
	)
	return err
}

// GetClues 读取条目的邻接线索。
func (m *MapEntryStore) GetClues(entryID string) ([]model.AdjacencyClue, error) {
	rows, err := m.db.Query(
		`SELECT id, entry_id, neighbor, direction, created_at
		 FROM adjacency_clues WHERE entry_id=? ORDER BY rowid`, entryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.AdjacencyClue{}
	for rows.Next() {
		var c model.AdjacencyClue
		if err := rows.Scan(&c.ID, &c.EntryID, &c.Neighbor, &c.Direction, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// CountEntries 统计条目总数（可按状态）。
func (m *MapEntryStore) CountEntries(status string) (int, error) {
	q := `SELECT COUNT(1) FROM map_entries`
	args := []any{}
	if status != "" {
		q += ` WHERE status=?`
		args = append(args, status)
	}
	var n int
	if err := m.db.QueryRow(q, args...).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

// marshalJSON 编码 JSON 字段。
func marshalJSON(v any) (string, error) {
	b, err := json.Marshal(v)
	return string(b), err
}

// unmarshalJSON 解码 JSON 字段。
func unmarshalJSON(s string, v any) error {
	if s == "" {
		return nil
	}
	return json.Unmarshal([]byte(s), v)
}

var _ = fmt.Sprintf // 保留 fmt 以备扩展

package store

import (
	"database/sql"
	"errors"

	"task190-toponymalign/internal/model"
)

// IndexStore 负责地图索引与快照条目的读写。
type IndexStore struct {
	db *sql.DB
}

// NewIndexStore 构造索引仓库。
func NewIndexStore(db *sql.DB) *IndexStore {
	return &IndexStore{db: db}
}

// InsertIndex 插入索引。
func (s *IndexStore) InsertIndex(idx *model.MapIndex) error {
	_, err := s.db.Exec(
		`INSERT INTO map_indexes (id, version, title, status, directory_era, base_index_id, created_at, published_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		idx.ID, idx.Version, idx.Title, idx.Status, idx.DirectoryEra,
		idx.BaseIndexID, idx.CreatedAt, idx.PublishedAt,
	)
	return err
}

// GetIndex 按 ID 读取索引。
func (s *IndexStore) GetIndex(id string) (*model.MapIndex, error) {
	var idx model.MapIndex
	err := s.db.QueryRow(
		`SELECT id, version, title, status, directory_era, base_index_id, created_at, published_at
		 FROM map_indexes WHERE id=?`, id,
	).Scan(&idx.ID, &idx.Version, &idx.Title, &idx.Status, &idx.DirectoryEra,
		&idx.BaseIndexID, &idx.CreatedAt, &idx.PublishedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.NotFoundf("索引 %s 不存在", id)
	}
	if err != nil {
		return nil, err
	}
	return &idx, nil
}

// GetIndexByVersion 按版本号读取索引。
func (s *IndexStore) GetIndexByVersion(version int) (*model.MapIndex, error) {
	var idx model.MapIndex
	err := s.db.QueryRow(
		`SELECT id, version, title, status, directory_era, base_index_id, created_at, published_at
		 FROM map_indexes WHERE version=?`, version,
	).Scan(&idx.ID, &idx.Version, &idx.Title, &idx.Status, &idx.DirectoryEra,
		&idx.BaseIndexID, &idx.CreatedAt, &idx.PublishedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.NotFoundf("索引版本 %d 不存在", version)
	}
	if err != nil {
		return nil, err
	}
	return &idx, nil
}

// ListIndexes 列出全部索引（版本倒序）。
func (s *IndexStore) ListIndexes() ([]model.MapIndex, error) {
	rows, err := s.db.Query(
		`SELECT id, version, title, status, directory_era, base_index_id, created_at, published_at
		 FROM map_indexes ORDER BY version DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.MapIndex{}
	for rows.Next() {
		var idx model.MapIndex
		if err := rows.Scan(&idx.ID, &idx.Version, &idx.Title, &idx.Status, &idx.DirectoryEra,
			&idx.BaseIndexID, &idx.CreatedAt, &idx.PublishedAt); err != nil {
			return nil, err
		}
		out = append(out, idx)
	}
	return out, rows.Err()
}

// NextVersion 返回下一个索引版本号。
func (s *IndexStore) NextVersion() (int, error) {
	var n int
	if err := s.db.QueryRow(`SELECT COALESCE(MAX(version), 0) + 1 FROM map_indexes`).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

// SetIndexStatus 更新索引状态。
//
// published_at 受冻结保护：仅在首次发布（旧值为空）写入；若旧值已存在，
// 即使传入新时间戳也不会改写，以保证索引一经发布其发布时间不可变。
func (s *IndexStore) SetIndexStatus(id, status, publishedAt string) error {
	_, err := s.db.Exec(
		`UPDATE map_indexes
		   SET status=?,
		       published_at=CASE
		         WHEN ?='' THEN published_at            -- 不传时间则保留（如替代/修订）
		         WHEN published_at='' THEN ?            -- 首次发布：写入
		         ELSE published_at                      -- 已发布：冻结，不改写
		       END
		 WHERE id=?`, status, publishedAt, publishedAt, id)
	return err
}

// InsertIndexEntry 插入索引快照条目。
// 同一 (index_id, entry_id) 的新决定替换旧决定（修订语义：快照反映最新对齐）。
func (s *IndexStore) InsertIndexEntry(e *model.IndexEntry) error {
	_, err := s.db.Exec(
		`INSERT OR REPLACE INTO index_entries (id, index_id, entry_id, entry_name, place_id, place_name, candidate_id, accepted_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		e.ID, e.IndexID, e.EntryID, e.EntryName, e.PlaceID, e.PlaceName,
		e.CandidateID, e.AcceptedAt,
	)
	return err
}

// ListIndexEntries 列出索引快照条目。
func (s *IndexStore) ListIndexEntries(indexID string) ([]model.IndexEntry, error) {
	rows, err := s.db.Query(
		`SELECT id, index_id, entry_id, entry_name, place_id, place_name, candidate_id, accepted_at
		 FROM index_entries WHERE index_id=? ORDER BY entry_name`, indexID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.IndexEntry{}
	for rows.Next() {
		var e model.IndexEntry
		if err := rows.Scan(&e.ID, &e.IndexID, &e.EntryID, &e.EntryName, &e.PlaceID,
			&e.PlaceName, &e.CandidateID, &e.AcceptedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// CountIndexes 统计索引总数。
func (s *IndexStore) CountIndexes() (int, error) {
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(1) FROM map_indexes`).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

package store

import (
	"database/sql"
	"errors"

	"task190-toponymalign/internal/model"
)

// PlaceStore 负责现代地名目录的读写。
type PlaceStore struct {
	db *sql.DB
}

// NewPlaceStore 构造地点仓库。
func NewPlaceStore(db *sql.DB) *PlaceStore {
	return &PlaceStore{db: db}
}

// InsertPlace 插入现代地点；名称冲突时返回 ErrDuplicate。
func (p *PlaceStore) InsertPlace(pl *model.ModernPlace) error {
	_, err := p.db.Exec(
		`INSERT INTO modern_places (id, name, latitude, longitude, level, unit_kind, status, merged_into_id, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		pl.ID, pl.Name, pl.Latitude, pl.Longitude, pl.Level, pl.UnitKind,
		pl.Status, pl.MergedIntoID, pl.CreatedAt, pl.UpdatedAt,
	)
	if isUniqueViolation(err) {
		return model.Conflictf("现代地点名称 %q 已存在", pl.Name)
	}
	return err
}

// GetPlace 按 ID 读取地点。
func (p *PlaceStore) GetPlace(id string) (*model.ModernPlace, error) {
	var pl model.ModernPlace
	err := p.db.QueryRow(
		`SELECT id, name, latitude, longitude, level, unit_kind, status, merged_into_id, created_at, updated_at
		 FROM modern_places WHERE id=?`, id,
	).Scan(&pl.ID, &pl.Name, &pl.Latitude, &pl.Longitude, &pl.Level, &pl.UnitKind,
		&pl.Status, &pl.MergedIntoID, &pl.CreatedAt, &pl.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.NotFoundf("现代地点 %s 不存在", id)
	}
	if err != nil {
		return nil, err
	}
	return &pl, nil
}

// FindPlaceByName 按名称或别名查找地点（返回首个匹配）。
func (p *PlaceStore) FindPlaceByName(name string) (*model.ModernPlace, error) {
	var pl model.ModernPlace
	err := p.db.QueryRow(
		`SELECT id, name, latitude, longitude, level, unit_kind, status, merged_into_id, created_at, updated_at
		 FROM modern_places WHERE name=? OR id IN (SELECT place_id FROM place_aliases WHERE alias=?)
		 ORDER BY CASE WHEN status='可用' THEN 0 ELSE 1 END LIMIT 1`, name, name,
	).Scan(&pl.ID, &pl.Name, &pl.Latitude, &pl.Longitude, &pl.Level, &pl.UnitKind,
		&pl.Status, &pl.MergedIntoID, &pl.CreatedAt, &pl.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.NotFoundf("现代地点 %q 不存在", name)
	}
	if err != nil {
		return nil, err
	}
	return &pl, nil
}

// UpdatePlace 更新地点基础字段。
func (p *PlaceStore) UpdatePlace(pl *model.ModernPlace) error {
	_, err := p.db.Exec(
		`UPDATE modern_places SET name=?, latitude=?, longitude=?, level=?, unit_kind=?, status=?, merged_into_id=?, updated_at=?
		 WHERE id=?`,
		pl.Name, pl.Latitude, pl.Longitude, pl.Level, pl.UnitKind,
		pl.Status, pl.MergedIntoID, pl.UpdatedAt, pl.ID,
	)
	return err
}

// SetPlaceStatus 原子更新地点状态。
func (p *PlaceStore) SetPlaceStatus(id, status, updatedAt string) error {
	_, err := p.db.Exec(
		`UPDATE modern_places SET status=?, updated_at=? WHERE id=?`, status, updatedAt, id)
	return err
}

// ListPlaces 列出地点（status 空 = 全部）。
func (p *PlaceStore) ListPlaces(status string, limit int) ([]model.ModernPlace, error) {
	q := `SELECT id, name, latitude, longitude, level, unit_kind, status, merged_into_id, created_at, updated_at
	      FROM modern_places`
	args := []any{}
	if status != "" {
		q += ` WHERE status=?`
		args = append(args, status)
	}
	q += ` ORDER BY created_at DESC LIMIT ?`
	args = append(args, limit)
	rows, err := p.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.ModernPlace{}
	for rows.Next() {
		var pl model.ModernPlace
		if err := rows.Scan(&pl.ID, &pl.Name, &pl.Latitude, &pl.Longitude, &pl.Level,
			&pl.UnitKind, &pl.Status, &pl.MergedIntoID, &pl.CreatedAt, &pl.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, pl)
	}
	return nil, rows.Err()
}

// AddAlias 添加别名（忽略重复）。
func (p *PlaceStore) AddAlias(placeID, alias string) error {
	_, err := p.db.Exec(`INSERT OR IGNORE INTO place_aliases (place_id, alias) VALUES (?, ?)`, placeID, alias)
	return err
}

// GetAliases 读取别名列表。
func (p *PlaceStore) GetAliases(placeID string) ([]string, error) {
	rows, err := p.db.Query(`SELECT alias FROM place_aliases WHERE place_id=? ORDER BY rowid`, placeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var a string
		if err := rows.Scan(&a); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// AddAdjacency 添加现代地点邻接关系；重复返回 nil（幂等）。
func (p *PlaceStore) AddAdjacency(a *model.PlaceAdjacency) error {
	_, err := p.db.Exec(
		`INSERT OR IGNORE INTO place_adjacencies (id, place_id, neighbor_id, direction, created_at)
		 VALUES (?, ?, ?, ?, ?)`,
		a.ID, a.PlaceID, a.NeighborID, a.Direction, a.CreatedAt,
	)
	return err
}

// GetAdjacencies 读取地点邻接关系。
func (p *PlaceStore) GetAdjacencies(placeID string) ([]model.PlaceAdjacency, error) {
	rows, err := p.db.Query(
		`SELECT id, place_id, neighbor_id, direction, created_at
		 FROM place_adjacencies WHERE place_id=? ORDER BY rowid`, placeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.PlaceAdjacency{}
	for rows.Next() {
		var a model.PlaceAdjacency
		if err := rows.Scan(&a.ID, &a.PlaceID, &a.NeighborID, &a.Direction, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// CountPlaces 统计地点总数。
func (p *PlaceStore) CountPlaces() (int, error) {
	var n int
	if err := p.db.QueryRow(`SELECT COUNT(1) FROM modern_places`).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

// isUniqueViolation 判断是否为 UNIQUE 约束冲突。
func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	return errors.Is(err, err) && contains(err.Error(), "UNIQUE constraint failed")
}

func contains(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

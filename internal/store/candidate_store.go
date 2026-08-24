package store

import (
	"database/sql"
	"errors"
	"fmt"

	"task190-toponymalign/internal/model"
)

// CandidateStore 负责对齐候选与复核决定的读写。
type CandidateStore struct {
	db *sql.DB
}

// NewCandidateStore 构造候选仓库。
func NewCandidateStore(db *sql.DB) *CandidateStore {
	return &CandidateStore{db: db}
}

// InsertCandidate 插入候选。
func (c *CandidateStore) InsertCandidate(cd *model.AlignmentCandidate) error {
	ev, _ := marshalJSON(cd.Evidence)
	sb, _ := marshalJSON(cd.ScoreBreakdown)
	_, err := c.db.Exec(
		`INSERT INTO align_candidates
		 (id, entry_id, place_id, status, name_score, hierarchy_score, adjacency_score, total_score, evidence, score_breakdown, created_at, reviewed_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		cd.ID, cd.EntryID, cd.PlaceID, cd.Status, cd.NameScore, cd.HierarchyScore,
		cd.AdjacencyScore, cd.TotalScore, ev, sb, cd.CreatedAt, cd.ReviewedAt,
	)
	return err
}

// GetCandidate 按 ID 读取候选。
func (c *CandidateStore) GetCandidate(id string) (*model.AlignmentCandidate, error) {
	var cd model.AlignmentCandidate
	var ev, sb string
	err := c.db.QueryRow(
		`SELECT id, entry_id, place_id, status, name_score, hierarchy_score, adjacency_score, total_score, evidence, score_breakdown, created_at, reviewed_at
		 FROM align_candidates WHERE id=?`, id,
	).Scan(&cd.ID, &cd.EntryID, &cd.PlaceID, &cd.Status, &cd.NameScore, &cd.HierarchyScore,
		&cd.AdjacencyScore, &cd.TotalScore, &ev, &sb, &cd.CreatedAt, &cd.ReviewedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.NotFoundf("候选 %s 不存在", id)
	}
	if err != nil {
		return nil, err
	}
	_ = unmarshalJSON(ev, &cd.Evidence)
	_ = unmarshalJSON(sb, &cd.ScoreBreakdown)
	return &cd, nil
}

// ListCandidatesByEntry 列出某条目的候选。
func (c *CandidateStore) ListCandidatesByEntry(entryID string) ([]model.AlignmentCandidate, error) {
	rows, err := c.db.Query(
		`SELECT id, entry_id, place_id, status, name_score, hierarchy_score, adjacency_score, total_score, evidence, score_breakdown, created_at, reviewed_at
		 FROM align_candidates WHERE entry_id=? ORDER BY total_score DESC`, entryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return c.scanRows(rows)
}

// ListCandidatesByPlace 列出某地点的候选。
func (c *CandidateStore) ListCandidatesByPlace(placeID string) ([]model.AlignmentCandidate, error) {
	rows, err := c.db.Query(
		`SELECT id, entry_id, place_id, status, name_score, hierarchy_score, adjacency_score, total_score, evidence, score_breakdown, created_at, reviewed_at
		 FROM align_candidates WHERE place_id=? ORDER BY total_score DESC`, placeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return c.scanRows(rows)
}

// ListAcceptedByEntry 读取条目的已接受候选（最多 1 条）。
func (c *CandidateStore) ListAcceptedByEntry(entryID string) ([]model.AlignmentCandidate, error) {
	rows, err := c.db.Query(
		`SELECT id, entry_id, place_id, status, name_score, hierarchy_score, adjacency_score, total_score, evidence, score_breakdown, created_at, reviewed_at
		 FROM align_candidates WHERE entry_id=? AND status=? ORDER BY total_score DESC`,
		entryID, model.CandidateAccepted)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return c.scanRows(rows)
}

func (c *CandidateStore) scanRows(rows *sql.Rows) ([]model.AlignmentCandidate, error) {
	out := []model.AlignmentCandidate{}
	for rows.Next() {
		var cd model.AlignmentCandidate
		var ev, sb string
		if err := rows.Scan(&cd.ID, &cd.EntryID, &cd.PlaceID, &cd.Status, &cd.NameScore,
			&cd.HierarchyScore, &cd.AdjacencyScore, &cd.TotalScore, &ev, &sb,
			&cd.CreatedAt, &cd.ReviewedAt); err != nil {
			return nil, err
		}
		_ = unmarshalJSON(ev, &cd.Evidence)
		_ = unmarshalJSON(sb, &cd.ScoreBreakdown)
		out = append(out, cd)
	}
	return out, rows.Err()
}

// UpdateCandidateStatus 更新候选状态与复核时间。
func (c *CandidateStore) UpdateCandidateStatus(id, status, reviewedAt string) error {
	_, err := c.db.Exec(
		`UPDATE align_candidates SET status=?, reviewed_at=? WHERE id=?`, status, reviewedAt, id)
	return err
}

// AcceptCandidateTx 在事务内把候选标记为已接受。
//
// 同一条目最多只能有一个已接受候选：由部分唯一索引
// idx_candidates_one_accepted（entry_id WHERE status='已接受'）在数据库层兜底。
// 当多个研究者并发接受同一条目的不同候选时，写事务被 BEGIN IMMEDIATE
// 串行化：先提交者成功置为已接受；后提交者命中部分唯一索引冲突，本次候选
// 被一致地降为已拒绝（该拒绝单独提交，随后返回 ErrAlreadyAccepted）。最终
// 恰有一个候选保持已接受，其余被一致拒绝。已接受的候选再次接受为幂等成功。
func (c *CandidateStore) AcceptCandidateTx(id, entryID, reviewedAt string) error {
	tx, err := c.db.Begin()
	if err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()
	res, err := tx.Exec(
		`UPDATE align_candidates SET status=?, reviewed_at=? WHERE id=? AND entry_id=?`,
		model.CandidateAccepted, reviewedAt, id, entryID)
	if err != nil {
		if isUniqueViolation(err) {
			// 同条目已有其他已接受候选：一致地拒绝当前候选并提交
			_, _ = tx.Exec(
				`UPDATE align_candidates SET status=?, reviewed_at=? WHERE id=?`,
				model.CandidateRejected, reviewedAt, id)
			if cerr := tx.Commit(); cerr != nil {
				return cerr
			}
			committed = true
			return model.ErrAlreadyAccepted
		}
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return model.NotFoundf("候选 %s 不存在", id)
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	committed = true
	return nil
}

// InsertDecision 写入复核决定。
func (c *CandidateStore) InsertDecision(d *model.ReviewDecision) error {
	_, err := c.db.Exec(
		`INSERT INTO review_decisions (id, candidate_id, entry_id, place_id, reviewer, verdict, note, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		d.ID, d.CandidateID, d.EntryID, d.PlaceID, d.Reviewer, d.Verdict, d.Note, d.CreatedAt,
	)
	return err
}

// ListDecisionsByCandidate 列出候选的复核决定。
func (c *CandidateStore) ListDecisionsByCandidate(candidateID string) ([]model.ReviewDecision, error) {
	rows, err := c.db.Query(
		`SELECT id, candidate_id, entry_id, place_id, reviewer, verdict, note, created_at
		 FROM review_decisions WHERE candidate_id=? ORDER BY created_at ASC`, candidateID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.ReviewDecision{}
	for rows.Next() {
		var d model.ReviewDecision
		if err := rows.Scan(&d.ID, &d.CandidateID, &d.EntryID, &d.PlaceID,
			&d.Reviewer, &d.Verdict, &d.Note, &d.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// CountCandidates 统计候选总数（可按状态）。
func (c *CandidateStore) CountCandidates(status string) (int, error) {
	q := `SELECT COUNT(1) FROM align_candidates`
	args := []any{}
	if status != "" {
		q += ` WHERE status=?`
		args = append(args, status)
	}
	var n int
	if err := c.db.QueryRow(q, args...).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

// inTx 复用 Store 的事务工具（同包内小工具）。
func (c *CandidateStore) inTx(fn func(tx *sql.Tx) error) error {
	tx, err := c.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

var _ = fmt.Sprintf

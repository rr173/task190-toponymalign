package store

import (
	"database/sql"
	"errors"

	"task190-toponymalign/internal/model"
)

// DisputeStore 负责争议的读写。
type DisputeStore struct {
	db *sql.DB
}

// NewDisputeStore 构造争议仓库。
func NewDisputeStore(db *sql.DB) *DisputeStore {
	return &DisputeStore{db: db}
}

// InsertDispute 创建争议。
func (d *DisputeStore) InsertDispute(dp *model.Dispute) error {
	_, err := d.db.Exec(
		`INSERT INTO disputes (id, candidate_id, entry_id, place_id, reviewer_a, verdict_a, reviewer_b, verdict_b, status, resolution, resolved_by, created_at, resolved_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		dp.ID, dp.CandidateID, dp.EntryID, dp.PlaceID, dp.ReviewerA, dp.VerdictA,
		dp.ReviewerB, dp.VerdictB, model.DisputeOpen, dp.Resolution, dp.ResolvedBy,
		dp.CreatedAt, dp.ResolvedAt,
	)
	return err
}

// GetDispute 按 ID 读取争议。
func (d *DisputeStore) GetDispute(id string) (*model.Dispute, error) {
	var dp model.Dispute
	err := d.db.QueryRow(
		`SELECT id, candidate_id, entry_id, place_id, reviewer_a, verdict_a, reviewer_b, verdict_b, status, resolution, resolved_by, created_at, resolved_at
		 FROM disputes WHERE id=?`, id,
	).Scan(&dp.ID, &dp.CandidateID, &dp.EntryID, &dp.PlaceID, &dp.ReviewerA, &dp.VerdictA,
		&dp.ReviewerB, &dp.VerdictB, &dp.Status, &dp.Resolution, &dp.ResolvedBy,
		&dp.CreatedAt, &dp.ResolvedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.NotFoundf("争议 %s 不存在", id)
	}
	if err != nil {
		return nil, err
	}
	return &dp, nil
}

// ListDisputes 列出争议（status 空 = 全部）。
func (d *DisputeStore) ListDisputes(status string) ([]model.Dispute, error) {
	q := `SELECT id, candidate_id, entry_id, place_id, reviewer_a, verdict_a, reviewer_b, verdict_b, status, resolution, resolved_by, created_at, resolved_at
	      FROM disputes`
	args := []any{}
	if status != "" {
		q += ` WHERE status=?`
		args = append(args, status)
	}
	q += ` ORDER BY created_at DESC`
	rows, err := d.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Dispute{}
	for rows.Next() {
		var dp model.Dispute
		if err := rows.Scan(&dp.ID, &dp.CandidateID, &dp.EntryID, &dp.PlaceID, &dp.ReviewerA,
			&dp.VerdictA, &dp.ReviewerB, &dp.VerdictB, &dp.Status, &dp.Resolution,
			&dp.ResolvedBy, &dp.CreatedAt, &dp.ResolvedAt); err != nil {
			return nil, err
		}
		out = append(out, dp)
	}
	return out, rows.Err()
}

// ResolveDispute 解决争议（幂等：已解决返回 false）。
func (d *DisputeStore) ResolveDispute(id, resolution, resolvedBy, resolvedAt string) (bool, error) {
	res, err := d.db.Exec(
		`UPDATE disputes SET status=?, resolution=?, resolved_by=?, resolved_at=?
		 WHERE id=? AND status=?`,
		model.DisputeResolved, resolution, resolvedBy, resolvedAt, id, model.DisputeOpen,
	)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// CountDisputes 统计争议总数。
func (d *DisputeStore) CountDisputes() (int, error) {
	var n int
	if err := d.db.QueryRow(`SELECT COUNT(1) FROM disputes`).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

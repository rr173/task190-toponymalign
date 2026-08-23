// Package mapentry 负责地图条目的导入、转写、层级证据与邻接线索管理。
package mapentry

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"

	"task190-toponymalign/internal/model"
	"task190-toponymalign/internal/store"
)

// Service 提供地图条目的领域操作。
type Service struct {
	entries *store.MapEntryStore
}

// NewService 构造地图条目服务。
func NewService(entries *store.MapEntryStore) *Service {
	return &Service{entries: entries}
}

// Fingerprint 由原始名称+来源+网格+时代计算稳定指纹，用于幂等导入。
func Fingerprint(rawName, mapSource, gridCell, eraLabel string) string {
	h := sha256.Sum256([]byte(strings.Join([]string{rawName, mapSource, gridCell, eraLabel}, "|")))
	return hex.EncodeToString(h[:12])
}

// ImportEntry 导入地图条目；指纹相同返回 (true, 已存在条目)。
func (s *Service) ImportEntry(rawName, mapSource, gridCell, eraLabel string) (*model.MapEntry, bool, error) {
	if strings.TrimSpace(rawName) == "" {
		return nil, false, model.Invalidf("原始地名不能为空")
	}
	fp := Fingerprint(rawName, mapSource, gridCell, eraLabel)
	e := &model.MapEntry{
		ID:          model.NewID("me"),
		Fingerprint: fp,
		RawName:     rawName,
		MapSource:   mapSource,
		GridCell:    gridCell,
		EraLabel:    eraLabel,
		Status:      model.MapEntryPendingTranscription,
		CreatedAt:   model.Timestamp(),
		UpdatedAt:   model.Timestamp(),
	}
	exists, err := s.entries.InsertEntry(e)
	if err != nil {
		return nil, false, err
	}
	if exists {
		// 幂等：返回数据库中已存在的条目，而不是本次构造的临时对象。
		stored, err := s.entries.GetEntryByFingerprint(fp)
		if err != nil {
			return nil, true, err
		}
		return stored, true, nil
	}
	return e, false, nil
}

// ImportEntryFull 导入条目并附带转写、层级、邻接。
func (s *Service) ImportEntryFull(in ImportInput) (*model.MapEntry, bool, error) {
	e, exists, err := s.ImportEntry(in.RawName, in.MapSource, in.GridCell, in.EraLabel)
	if err != nil {
		return nil, exists, err
	}
	if exists {
		stored, err := s.entries.GetEntryByFingerprint(Fingerprint(in.RawName, in.MapSource, in.GridCell, in.EraLabel))
		if err != nil {
			return nil, true, err
		}
		_ = stored
		return e, true, nil
	}
	for _, t := range in.Transcripts {
		if err := s.AddTranscript(e.ID, t); err != nil {
			return nil, false, err
		}
	}
	for _, lv := range in.AdminLevels {
		level := model.AdminLevel{
			ID: model.NewID("al"), EntryID: e.ID, Level: lv.Level,
			UnitName: lv.UnitName, UnitKind: lv.UnitKind, EraLabel: lv.EraLabel,
			CreatedAt: model.Timestamp(),
		}
		if err := s.entries.AddAdminLevel(&level); err != nil {
			return nil, false, err
		}
	}
	for _, cl := range in.Clues {
		clue := model.AdjacencyClue{
			ID: model.NewID("ac"), EntryID: e.ID, Neighbor: cl.Neighbor,
			Direction: cl.Direction, CreatedAt: model.Timestamp(),
		}
		if err := s.entries.AddClue(&clue); err != nil {
			return nil, false, err
		}
	}
	// 有转写即进入待匹配
	if len(in.Transcripts) > 0 {
		if err := s.MarkReadyToMatch(e.ID); err != nil {
			return nil, false, err
		}
	}
	return e, false, nil
}

// ImportInput 是完整导入的入参。
type ImportInput struct {
	RawName     string
	MapSource   string
	GridCell    string
	EraLabel    string
	Transcripts []string
	AdminLevels []AdminLevelInput
	Clues       []ClueInput
}

// AdminLevelInput 层级证据入参。
type AdminLevelInput struct {
	Level    int    `json:"level"`
	UnitName string `json:"unit_name"`
	UnitKind string `json:"unit_kind"`
	EraLabel string `json:"era_label"`
}

// ClueInput 邻接线索入参。
type ClueInput struct {
	Neighbor  string `json:"neighbor"`
	Direction string `json:"direction"`
}

// AddTranscript 追加转写；转写非空时条目进入待匹配。
func (s *Service) AddTranscript(entryID, transcript string) error {
	if strings.TrimSpace(transcript) == "" {
		return model.Invalidf("转写不能为空")
	}
	if err := s.entries.AddTranscript(entryID, transcript); err != nil {
		return err
	}
	return s.MarkReadyToMatch(entryID)
}

// MarkReadyToMatch 把待转写条目推进到待匹配。
func (s *Service) MarkReadyToMatch(entryID string) error {
	e, err := s.entries.GetEntry(entryID)
	if err != nil {
		return err
	}
	if e.Status != model.MapEntryPendingTranscription {
		return nil // 已进入更后阶段，不倒退
	}
	_, err = s.entries.SetStatus(entryID, model.MapEntryPendingMatch, model.Timestamp())
	return err
}

// AddAdminLevel 添加层级证据并做环检测。
func (s *Service) AddAdminLevel(entryID string, lv model.AdminLevel) error {
	lv.EntryID = entryID
	lv.ID = model.NewID("al")
	lv.CreatedAt = model.Timestamp()
	if strings.TrimSpace(lv.UnitName) == "" {
		return model.Invalidf("层级单位名称不能为空")
	}
	if lv.Level < 0 {
		return model.Invalidf("层级必须 >= 0")
	}
	// 环检测：同一单位名不得出现在两个不同层级
	existing, err := s.entries.GetAdminLevels(entryID)
	if err != nil {
		return err
	}
	for _, ex := range existing {
		if ex.UnitName == lv.UnitName && ex.Level != lv.Level {
			return model.ErrCycle
		}
	}
	return s.entries.AddAdminLevel(&lv)
}

// AddClue 添加邻接线索。
func (s *Service) AddClue(entryID string, clue model.AdjacencyClue) error {
	clue.EntryID = entryID
	clue.ID = model.NewID("ac")
	clue.CreatedAt = model.Timestamp()
	if strings.TrimSpace(clue.Neighbor) == "" {
		return model.Invalidf("邻接地物名不能为空")
	}
	return s.entries.AddClue(&clue)
}

// GetDetail 返回条目完整视图。
func (s *Service) GetDetail(entryID string) (*model.MapEntryDetail, error) {
	e, err := s.entries.GetEntry(entryID)
	if err != nil {
		return nil, err
	}
	levels, err := s.entries.GetAdminLevels(entryID)
	if err != nil {
		return nil, err
	}
	clues, err := s.entries.GetClues(entryID)
	if err != nil {
		return nil, err
	}
	transcripts, err := s.entries.GetTranscripts(entryID)
	if err != nil {
		return nil, err
	}
	e.Transcripts = transcripts
	return &model.MapEntryDetail{Entry: *e, AdminLevels: levels, Clues: clues}, nil
}

// List 列出条目。
func (s *Service) List(status string, limit int) ([]model.MapEntry, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	return s.entries.ListEntries(status, limit)
}

// Sealed 检查条目是否封存。
func (s *Service) Sealed(entryID string) (bool, error) {
	e, err := s.entries.GetEntry(entryID)
	if err != nil {
		return false, err
	}
	return e.Status == model.MapEntrySealed, nil
}

// SetStatus 直接转移条目状态（供服务编排调用）。
func (s *Service) SetStatus(entryID, status string) error {
	if !model.ValidMapEntryStatuses[status] {
		return model.Invalidf("非法条目状态 %q", status)
	}
	_, err := s.entries.SetStatus(entryID, status, model.Timestamp())
	return err
}

// PendingMatchEntries 返回待匹配条目（重启恢复队列）。
func (s *Service) PendingMatchEntries() ([]model.MapEntry, error) {
	return s.entries.ListEntries(model.MapEntryPendingMatch, 500)
}

// SortedAdminUnits 返回按层级排序的单位名（供候选评分使用）。
func SortedAdminUnits(levels []model.AdminLevel) []string {
	sort.Slice(levels, func(i, j int) bool { return levels[i].Level < levels[j].Level })
	out := make([]string, 0, len(levels))
	for _, l := range levels {
		out = append(out, l.UnitName)
	}
	return out
}

// Package evidence 负责对齐证据的核对：层级连续性与邻接一致性的事实查询。
package evidence

import (
	"task190-toponymalign/internal/model"
	"task190-toponymalign/internal/store"
)

// Service 提供证据查询与核对。
type Service struct {
	entries *store.MapEntryStore
	places  *store.PlaceStore
	cands   *store.CandidateStore
}

// NewService 构造证据服务。
func NewService(entries *store.MapEntryStore, places *store.PlaceStore, cands *store.CandidateStore) *Service {
	return &Service{entries: entries, places: places, cands: cands}
}

// EvidenceBundle 一次查询返回的证据聚合。
type EvidenceBundle struct {
	Entry       *model.MapEntry      `json:"entry"`
	EntryLevels []model.AdminLevel   `json:"entry_levels"`
	EntryClues  []model.AdjacencyClue `json:"entry_clues"`
	Place       *model.ModernPlace   `json:"place"`
	PlaceAliases []string            `json:"place_aliases"`
	PlaceNeighbors []string          `json:"place_neighbors"`
	Decisions   []model.ReviewDecision `json:"decisions"`
}

// GatherForCandidate 汇总候选的双方证据。
func (s *Service) GatherForCandidate(candidateID string) (*EvidenceBundle, error) {
	cd, err := s.cands.GetCandidate(candidateID)
	if err != nil {
		return nil, err
	}
	entry, err := s.entries.GetEntry(cd.EntryID)
	if err != nil {
		return nil, err
	}
	levels, err := s.entries.GetAdminLevels(cd.EntryID)
	if err != nil {
		return nil, err
	}
	clues, err := s.entries.GetClues(cd.EntryID)
	if err != nil {
		return nil, err
	}
	place, err := s.places.GetPlace(cd.PlaceID)
	if err != nil {
		return nil, err
	}
	aliases, err := s.places.GetAliases(cd.PlaceID)
	if err != nil {
		return nil, err
	}
	neighbors, err := s.placeNeighborNames(cd.PlaceID)
	if err != nil {
		return nil, err
	}
	decisions, err := s.cands.ListDecisionsByCandidate(candidateID)
	if err != nil {
		return nil, err
	}
	return &EvidenceBundle{
		Entry: entry, EntryLevels: levels, EntryClues: clues,
		Place: place, PlaceAliases: aliases, PlaceNeighbors: neighbors,
		Decisions: decisions,
	}, nil
}

// placeNeighborNames 读取邻接地物名称（跳过停用/合并）。
func (s *Service) placeNeighborNames(placeID string) ([]string, error) {
	adjs, err := s.places.GetAdjacencies(placeID)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(adjs))
	for _, a := range adjs {
		nb, err := s.places.GetPlace(a.NeighborID)
		if err != nil {
			continue
		}
		if nb.Status == model.PlaceRetired || nb.Status == model.PlaceMerged {
			continue
		}
		out = append(out, nb.Name)
	}
	return out, nil
}

// VerifyAcceptable 核对候选是否满足接受条件：
//  1. 名称相似度 ≥ 0.6（强名称证据）
//  2. 或名称 ≥ 0.4 且（层级或邻接 ≥ 0.5）
//
// 无证据强制接受被拒绝。
func (s *Service) VerifyAcceptable(cd *model.AlignmentCandidate) error {
	if cd.TotalScore < 0.4 {
		return model.ErrNoEvidence
	}
	nameOK := cd.NameScore >= 0.6
	supportOK := cd.NameScore >= 0.4 && (cd.HierarchyScore >= 0.5 || cd.AdjacencyScore >= 0.5)
	if !nameOK && !supportOK {
		return model.ErrUnsatisfied
	}
	return nil
}

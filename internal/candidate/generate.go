package candidate

import (
	"task190-toponymalign/internal/model"
	"task190-toponymalign/internal/store"
)

// Generator 生成候选：把地图条目与目录中全部可用地点配对评分。
type Generator struct {
	entries  *store.MapEntryStore
	places   *store.PlaceStore
	cands    *store.CandidateStore
	placeSvc *PlaceResolver
}

// NewGenerator 构造候选生成器。
func NewGenerator(entries *store.MapEntryStore, places *store.PlaceStore, cands *store.CandidateStore, placeSvc *PlaceResolver) *Generator {
	return &Generator{entries: entries, places: places, cands: cands, placeSvc: placeSvc}
}

// GenerateForEntry 为单条目生成候选。
//
// 增量语义：已存在候选的（条目,地点）配对——无论该候选是被接受、待复核
// 还是被拒绝——一律跳过，仅为目录中尚未生成过候选的活动地点补充候选。
// 这样目录新增/更新地点后重新调用即可补全，又不会重复生成已有候选。
// 特别地，被拒绝的配对不会因重新生成而在数据库中留下第二条相同记录：
// 研究者已就某（条目,地点）做出拒绝裁决，重新生成不应复活该配对。
//
// 表层 ux_cand_entry_place 在 (entry_id, place_id) 上施加唯一约束，
// 作为数据库级兜底：即便存在并发或竞态，也无法插入第二条相同配对。
func (g *Generator) GenerateForEntry(entryID string) ([]model.AlignmentCandidate, error) {
	detail, err := g.entryContext(entryID)
	if err != nil {
		return nil, err
	}
	// 含已拒绝候选在内，用于按（条目,地点）配对去重
	existing, err := g.cands.ListAllByEntry(entryID)
	if err != nil {
		return nil, err
	}
	covered := map[string]bool{}
	for _, c := range existing {
		covered[c.PlaceID] = true
	}

	places, err := g.places.ListPlaces(model.PlaceActive, 500)
	if err != nil {
		return nil, err
	}
	created := make([]model.AlignmentCandidate, 0, len(places))
	for i := range places {
		pl := &places[i]
		if covered[pl.ID] {
			continue
		}
		cand, err := g.buildCandidate(detail, pl)
		if err != nil {
			continue // 单点失败不阻断整体
		}
		if err := g.cands.InsertCandidate(cand); err != nil {
			return nil, err
		}
		created = append(created, *cand)
	}
	return append(existing, created...), nil
}

// entryContext 组装条目侧评分上下文。
func (g *Generator) entryContext(entryID string) (*model.MapEntryDetail, error) {
	detail, err := g.entryDetail(entryID)
	if err != nil {
		return nil, err
	}
	transcripts, err := g.entries.GetTranscripts(entryID)
	if err != nil {
		return nil, err
	}
	detail.Entry.Transcripts = transcripts
	return detail, nil
}

// entryDetail 是包装，便于未来扩展。
func (g *Generator) entryDetail(entryID string) (*model.MapEntryDetail, error) {
	e, err := g.entries.GetEntry(entryID)
	if err != nil {
		return nil, err
	}
	levels, err := g.entries.GetAdminLevels(entryID)
	if err != nil {
		return nil, err
	}
	clues, err := g.entries.GetClues(entryID)
	if err != nil {
		return nil, err
	}
	return &model.MapEntryDetail{Entry: *e, AdminLevels: levels, Clues: clues}, nil
}

// buildCandidate 为条目与地点构建候选并评分。
func (g *Generator) buildCandidate(detail *model.MapEntryDetail, pl *model.ModernPlace) (*model.AlignmentCandidate, error) {
	aliases, err := g.places.GetAliases(pl.ID)
	if err != nil {
		return nil, err
	}
	neighbors, err := g.placeSvc.NeighborNames(pl.ID)
	if err != nil {
		return nil, err
	}

	units := make([]string, 0, len(detail.AdminLevels))
	for _, l := range detail.AdminLevels {
		units = append(units, l.UnitName)
	}
	clues := make([]string, 0, len(detail.Clues))
	for _, c := range detail.Clues {
		clues = append(clues, c.Neighbor)
	}

	in := ScoreInput{
		EntryName:      detail.Entry.RawName,
		Transcripts:    detail.Entry.Transcripts,
		EntryUnits:     units,
		EntryClues:     clues,
		PlaceName:      pl.Name,
		PlaceAliases:   aliases,
		PlaceUnits:     []string{pl.Name}, // 目录以地点自身为最细单位
		PlaceNeighbors: neighbors,
	}
	total, name, hier, adj, evidence, breakdown := Score(in)

	return &model.AlignmentCandidate{
		ID:             model.NewID("cand"),
		EntryID:        detail.Entry.ID,
		EntryName:      detail.Entry.RawName,
		PlaceID:        pl.ID,
		PlaceName:      pl.Name,
		Status:         Classify(total),
		NameScore:      name,
		HierarchyScore: hier,
		AdjacencyScore: adj,
		TotalScore:     total,
		Evidence:       evidence,
		ScoreBreakdown: breakdown,
		CreatedAt:      model.Timestamp(),
	}, nil
}

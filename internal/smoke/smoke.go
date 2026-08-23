// Package smoke 提供 --smoke-test 自检：真实创建数据、执行业务闭环、
// 关闭并重开数据库验证重启恢复。
package smoke

import (
	"fmt"
	"os"
	"path/filepath"

	"task190-toponymalign/internal/mapentry"
	"task190-toponymalign/internal/model"
	"task190-toponymalign/internal/service"
	"task190-toponymalign/internal/store"
)

// Run 执行端到端自检。
//
// 场景（与 REQ-053 端到端描述对齐）：
//  1. 导入旧地名「沧州故城」条目（含转写、层级、邻接线索）。
//  2. 登记现代地点目录（含别名与邻接）。
//  3. 生成候选，两个候选因读法相近出现；邻接证据排除其一。
//  4. 复核接受强匹配候选，拒绝弱匹配候选。
//  5. 发布索引 v1；目录拆分地点后修订索引 v2，旧决定与证据保持可查询。
//  6. 关闭数据库并重开，验证全部实体与索引仍可读取（重启恢复）。
func Run(st *store.Store, dbPath string) error {
	app := service.NewApp(st)

	// 1. 导入地图条目（含完整上下文）
	entry, _, err := app.Entries.ImportEntryFull(mapentry.ImportInput{
		RawName:   "沧州故城",
		MapSource: "嘉靖河间府志·舆地图",
		GridCell:  "甲三",
		EraLabel:  "明代",
		Transcripts: []string{"沧州故城", "沧州旧城"},
		AdminLevels: []mapentry.AdminLevelInput{
			{Level: 0, UnitName: "河间府", UnitKind: "府", EraLabel: "明代"},
			{Level: 1, UnitName: "沧州", UnitKind: "州", EraLabel: "明代"},
		},
		Clues: []mapentry.ClueInput{
			{Neighbor: "长芦", Direction: "东"},
			{Neighbor: "南皮", Direction: "南"},
		},
	})
	if err != nil {
		return fmt.Errorf("导入条目失败: %w", err)
	}
	if err := app.Entries.SetStatus(entry.ID, model.MapEntryPendingMatch); err != nil {
		return fmt.Errorf("推进条目状态失败: %w", err)
	}

	// 2. 登记现代地点目录
	placeCang, err := app.Directory.CreatePlace("沧州市", 38.31, 116.86, 2, "地级市",
		[]string{"沧州", "沧州故城"})
	if err != nil {
		return fmt.Errorf("创建沧州市失败: %w", err)
	}
	placeChanglu, err := app.Directory.CreatePlace("长芦镇", 38.35, 116.90, 3, "镇", nil)
	if err != nil {
		return fmt.Errorf("创建长芦镇失败: %w", err)
	}
	placeNanpi, err := app.Directory.CreatePlace("南皮县", 38.04, 116.70, 3, "县", nil)
	if err != nil {
		return fmt.Errorf("创建南皮县失败: %w", err)
	}
	if err := app.Directory.AddAdjacency(placeCang.ID, placeChanglu.ID, "东"); err != nil {
		return fmt.Errorf("添加邻接失败: %w", err)
	}
	if err := app.Directory.AddAdjacency(placeCang.ID, placeNanpi.ID, "南"); err != nil {
		return fmt.Errorf("添加邻接失败: %w", err)
	}

	// 3. 生成候选：两个候选，一个因名称+邻接胜出，一个仅名称弱匹配
	cands, err := app.Candidate.GenerateForEntry(entry.ID)
	if err != nil {
		return fmt.Errorf("生成候选失败: %w", err)
	}
	if len(cands) < 2 {
		return fmt.Errorf("期望至少 2 个候选，实际 %d", len(cands))
	}

	// 4. 复核：接受得分最高候选（需通过证据核对），拒绝其余
	var accepted *model.AlignmentCandidate
	for i := range cands {
		c := &cands[i]
		if c.PlaceID == placeCang.ID {
			accepted = c
		}
	}
	if accepted == nil {
		return fmt.Errorf("未找到指向沧州市的候选")
	}
	// 先尝试无证据候选的拒绝路径（南皮县候选）
	for i := range cands {
		c := &cands[i]
		if c.PlaceID != placeCang.ID {
			if _, _, err := app.Review(c.ID, "reviewer-1", model.VerdictReject, "读法相近但层级不符"); err != nil {
				return fmt.Errorf("拒绝候选失败: %w", err)
			}
		}
	}
	reviewed, dispute, err := app.Review(accepted.ID, "reviewer-1", model.VerdictAccept, "名称、层级、邻接证据充分")
	if err != nil {
		return fmt.Errorf("接受候选失败: %w", err)
	}
	if dispute != nil {
		return fmt.Errorf("不应产生争议: %+v", dispute)
	}
	if reviewed.Status != model.CandidateAccepted {
		return fmt.Errorf("候选应为已接受，实际 %s", reviewed.Status)
	}

	// 5a. 发布索引 v1
	idx1, err := app.Index.CreateDraft("沧州地区地名索引 v1", "2026")
	if err != nil {
		return fmt.Errorf("创建索引失败: %w", err)
	}
	if _, err := app.Index.SnapshotFromAccepted(idx1.ID); err != nil {
		return fmt.Errorf("生成快照失败: %w", err)
	}
	if _, err := app.Index.Publish(idx1.ID); err != nil {
		return fmt.Errorf("发布索引失败: %w", err)
	}

	// 5b. 目录拆分：新建“沧县”（别名命中条目转写，邻接指向长芦）→ 修订索引 v2
	placeCangxian, err := app.Directory.CreatePlace("沧县", 38.30, 116.87, 3, "县", []string{"沧州旧城"})
	if err != nil {
		return fmt.Errorf("创建沧县失败: %w", err)
	}
	if err := app.Directory.AddAdjacency(placeCangxian.ID, placeChanglu.ID, "东"); err != nil {
		return fmt.Errorf("添加沧县邻接失败: %w", err)
	}
	// 为修订生成新候选（增量：仅为沧县补充候选）
	newCands, err := app.Candidate.GenerateForEntry(entry.ID)
	if err != nil {
		return fmt.Errorf("重新生成候选失败: %w", err)
	}
	var revisedCandidateID string
	for i := range newCands {
		c := &newCands[i]
		if c.PlaceID == placeCangxian.ID {
			if _, _, err := app.Review(c.ID, "reviewer-1", model.VerdictAccept, "拆分后指向沧县"); err != nil {
				return fmt.Errorf("接受修订候选失败: %w", err)
			}
			revisedCandidateID = c.ID
		}
	}
	if revisedCandidateID == "" {
		return fmt.Errorf("未生成指向沧县的修订候选")
	}
	idx2, err := app.Index.Revise(idx1.ID, "沧州地区地名索引 v2")
	if err != nil {
		return fmt.Errorf("修订索引失败: %w", err)
	}
	if _, err := app.Index.Publish(idx2.ID); err != nil {
		return fmt.Errorf("发布修订索引失败: %w", err)
	}

	// 差异比对：v2 应包含对沧县的新对齐（相对 v1）
	diff, err := app.Index.Diff(idx1.Version, idx2.Version)
	if err != nil {
		return fmt.Errorf("计算差异失败: %w", err)
	}
	if len(diff.Added) == 0 && len(diff.Removed) == 0 {
		return fmt.Errorf("期望索引 v2 与 v1 存在差异")
	}

	// 6. 关闭并重开数据库验证重启恢复
	if err := st.Close(); err != nil {
		return fmt.Errorf("关闭数据库失败: %w", err)
	}
	st2, err := store.Open(filepath.Dir(dbPath), filepath.Base(dbPath))
	if err != nil {
		return fmt.Errorf("重开数据库失败: %w", err)
	}
	defer st2.Close()
	app2 := service.NewApp(st2)

	restoredEntry, err := app2.Entries.GetDetail(entry.ID)
	if err != nil {
		return fmt.Errorf("重启后读取条目失败: %w", err)
	}
	if restoredEntry.Entry.Status != model.MapEntryAligned {
		return fmt.Errorf("重启后条目状态应为已对齐，实际 %s", restoredEntry.Entry.Status)
	}
	restoredCands, err := app2.CandidateCandidate(revisedCandidateID)
	if err != nil {
		return fmt.Errorf("重启后读取候选失败: %w", err)
	}
	if restoredCands.Status != model.CandidateAccepted {
		return fmt.Errorf("重启后候选应为已接受，实际 %s", restoredCands.Status)
	}
	idx2r, _, err := app2.Index.Get(idx2.ID)
	if err != nil {
		return fmt.Errorf("重启后读取索引失败: %w", err)
	}
	if idx2r.Status != model.IndexPublished {
		return fmt.Errorf("重启后索引应为已发布，实际 %s", idx2r.Status)
	}

	// 清理自检数据库文件（保留运行时体验：也可选择保留）
	_ = os.Remove(dbPath)
	_ = os.Remove(dbPath + "-wal")
	_ = os.Remove(dbPath + "-shm")

	fmt.Printf("smoke-test 通过：条目=%s 候选=%d 已接受=%s 索引v%d/v%d 差异added=%d removed=%d\n",
		entry.ID, len(cands), accepted.ID, idx1.Version, idx2.Version, len(diff.Added), len(diff.Removed))
	return nil
}

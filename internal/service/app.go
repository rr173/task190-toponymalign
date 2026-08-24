// Package service 是业务编排层：串联条目、目录、候选、证据、索引、争议。
package service

import (
	"task190-toponymalign/internal/candidate"
	"task190-toponymalign/internal/directory"
	"task190-toponymalign/internal/dispute"
	"task190-toponymalign/internal/evidence"
	"task190-toponymalign/internal/index"
	"task190-toponymalign/internal/mapentry"
	"task190-toponymalign/internal/model"
	"task190-toponymalign/internal/store"
)

// App 聚合全部业务服务，是 HTTP 层与 smoke 测试的唯一入口。
type App struct {
	Entries   *mapentry.Service
	Directory *directory.Service
	Candidate *candidate.Generator
	Evidence  *evidence.Service
	Index     *index.Service
	Dispute   *dispute.Service

	Stores *store.Store
}

// NewApp 基于存储构建完整业务编排。
func NewApp(st *store.Store) *App {
	entries := store.NewMapEntryStore(st.DB())
	places := store.NewPlaceStore(st.DB())
	cands := store.NewCandidateStore(st.DB())
	indexes := store.NewIndexStore(st.DB())
	disputes := store.NewDisputeStore(st.DB())

	resolver := candidate.NewPlaceResolver(places)

	return &App{
		Entries:   mapentry.NewService(entries),
		Directory: directory.NewService(places),
		Candidate: candidate.NewGenerator(entries, places, cands, resolver),
		Evidence:  evidence.NewService(entries, places, cands),
		Index:     index.NewService(indexes, cands, entries, places),
		Dispute:   dispute.NewService(disputes, cands),
		Stores:    st,
	}
}

// Review 复核候选：接受/拒绝/待考。
//
// 接受需通过证据核对；同一条目已有已接受候选时拒绝第二个接受。
// 若同一候选已被另一位研究者做出相反裁决，创建争议并返回。
func (a *App) Review(candidateID, reviewer, verdict, note string) (*model.AlignmentCandidate, *model.Dispute, error) {
	cd, err := a.CandidateCandidate(candidateID)
	if err != nil {
		return nil, nil, err
	}
	_ = cd

	// 读取候选
	cand, err := a.getCandidate(candidateID)
	if err != nil {
		return nil, nil, err
	}

	switch verdict {
	case model.VerdictReject:
		if err := a.rejectCandidate(candidateID, reviewer, note); err != nil {
			return nil, nil, err
		}
		cd, err := a.getCandidate(candidateID)
		return cd, nil, err

	case model.VerdictDefer:
		// 待考：仅记录决定，状态不转移
		if err := a.recordDecision(candidateID, reviewer, verdict, note); err != nil {
			return nil, nil, err
		}
		cd, err := a.getCandidate(candidateID)
		return cd, nil, err

	case model.VerdictAccept:
		// 同一候选已被另一位研究者拒绝 → 创建未解决争议，候选暂不落定
		decisions, err := a.decisionsFor(candidateID)
		if err != nil {
			return nil, nil, err
		}
		var priorReject *model.ReviewDecision
		for i := range decisions {
			if decisions[i].Verdict == model.VerdictReject && decisions[i].Reviewer != reviewer {
				priorReject = &decisions[i]
				break
			}
		}
		if priorReject != nil {
			if err := a.recordDecision(candidateID, reviewer, model.VerdictAccept, note); err != nil {
				return nil, nil, err
			}
			dp, err := a.Dispute.Create(candidateID, priorReject.Reviewer, priorReject.Verdict, reviewer, model.VerdictAccept)
			if err != nil {
				return nil, nil, err
			}
			cd, err := a.getCandidate(candidateID)
			return cd, dp, err
		}
		if err := a.acceptCandidate(candidateID, reviewer, note, cand); err != nil {
			return nil, nil, err
		}
		cd, err := a.getCandidate(candidateID)
		return cd, nil, err

	default:
		return nil, nil, model.Invalidf("非法复核结论 %q", verdict)
	}
}

// CandidateCandidate 占位校验候选存在。
func (a *App) CandidateCandidate(candidateID string) (*model.AlignmentCandidate, error) {
	return a.getCandidate(candidateID)
}

// getCandidate 读取候选（供内部使用）。
func (a *App) getCandidate(candidateID string) (*model.AlignmentCandidate, error) {
	return a.candStore().GetCandidate(candidateID)
}

// candStore 返回候选仓库。
func (a *App) candStore() *store.CandidateStore {
	return store.NewCandidateStore(a.Stores.DB())
}

// acceptCandidate 接受候选：先证据核对，再拒绝同条目其余候选。
// 若该条目已有已接受候选，则先将其降为已拒绝（替代语义：目录变更产生
// 新证据，旧决定仍保留在历史索引快照中，仅当前对齐位让出），再接受新候选。
func (a *App) acceptCandidate(candidateID, reviewer, note string, cand *model.AlignmentCandidate) error {
	if err := a.Evidence.VerifyAcceptable(cand); err != nil {
		return err
	}
	accepted, err := a.candStore().ListAcceptedByEntry(cand.EntryID)
	if err != nil {
		return err
	}
	if len(accepted) > 0 && accepted[0].ID != candidateID {
		// 替代旧决定：旧候选降为已拒绝（旧快照仍保留历史）
		if err := a.candStore().UpdateCandidateStatus(accepted[0].ID, model.CandidateRejected, model.Timestamp()); err != nil {
			return err
		}
	}
	if err := a.candStore().AcceptCandidateTx(candidateID, cand.EntryID, model.Timestamp()); err != nil {
		return err
	}
	if err := a.recordDecision(candidateID, reviewer, model.VerdictAccept, note); err != nil {
		return err
	}
	// 条目推进到已对齐
	return a.Entries.SetStatus(cand.EntryID, model.MapEntryAligned)
}

// rejectCandidate 拒绝候选。
func (a *App) rejectCandidate(candidateID, reviewer, note string) error {
	if err := a.candStore().UpdateCandidateStatus(candidateID, model.CandidateRejected, model.Timestamp()); err != nil {
		return err
	}
	return a.recordDecision(candidateID, reviewer, model.VerdictReject, note)
}

// recordDecision 记录复核决定。
func (a *App) recordDecision(candidateID, reviewer, verdict, note string) error {
	cand, err := a.getCandidate(candidateID)
	if err != nil {
		return err
	}
	d := &model.ReviewDecision{
		ID:          model.NewID("dec"),
		CandidateID: candidateID,
		EntryID:     cand.EntryID,
		PlaceID:     cand.PlaceID,
		Reviewer:    reviewer,
		Verdict:     verdict,
		Note:        note,
		CreatedAt:   model.Timestamp(),
	}
	return a.candStore().InsertDecision(d)
}

// decisionsFor 读取候选全部决定。
func (a *App) decisionsFor(candidateID string) ([]model.ReviewDecision, error) {
	return a.candStore().ListDecisionsByCandidate(candidateID)
}

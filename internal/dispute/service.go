// Package dispute 负责复核争议的创建与解决。
package dispute

import (
	"task190-toponymalign/internal/model"
	"task190-toponymalign/internal/store"
)

// Service 提供争议领域操作。
type Service struct {
	disputes *store.DisputeStore
	cands    *store.CandidateStore
}

// NewService 构造争议服务。
func NewService(disputes *store.DisputeStore, cands *store.CandidateStore) *Service {
	return &Service{disputes: disputes, cands: cands}
}

// Create 两个研究者相反裁决时创建未解决争议，留待仲裁者裁定。
// verdictA/verdictB 必须相反（accept vs reject）。
func (s *Service) Create(candidateID, reviewerA, verdictA, reviewerB, verdictB string) (*model.Dispute, error) {
	cd, err := s.cands.GetCandidate(candidateID)
	if err != nil {
		return nil, err
	}
	if verdictA == verdictB {
		return nil, model.Invalidf("裁决相同无需争议")
	}
	if !(verdictA == model.VerdictAccept || verdictA == model.VerdictReject) ||
		!(verdictB == model.VerdictAccept || verdictB == model.VerdictReject) {
		return nil, model.Invalidf("争议仅支持 accept/reject 相反裁决")
	}
	if reviewerA == reviewerB {
		return nil, model.Invalidf("两个研究者不能是同一个人")
	}
	dp := &model.Dispute{
		ID:          model.NewID("disp"),
		CandidateID: candidateID,
		EntryID:     cd.EntryID,
		PlaceID:     cd.PlaceID,
		ReviewerA:   reviewerA,
		VerdictA:    verdictA,
		ReviewerB:   reviewerB,
		VerdictB:    verdictB,
		Status:      model.DisputeOpen,
		CreatedAt:   model.Timestamp(),
	}
	if err := s.disputes.InsertDispute(dp); err != nil {
		return nil, err
	}
	return dp, nil
}

// Resolve 解决争议：决议 accept → 接受候选；reject → 拒绝候选。
// 返回解决后的候选状态。
func (s *Service) Resolve(disputeID, resolution, resolvedBy string) (*model.Dispute, string, error) {
	dp, err := s.disputes.GetDispute(disputeID)
	if err != nil {
		return nil, "", err
	}
	if dp.Status != model.DisputeOpen {
		return nil, "", model.Conflictf("争议 %s 已解决", disputeID)
	}
	if resolution != model.VerdictAccept && resolution != model.VerdictReject {
		return nil, "", model.Invalidf("决议必须是 accept 或 reject")
	}
	updated, err := s.disputes.ResolveDispute(disputeID, resolution, resolvedBy, model.Timestamp())
	if err != nil {
		return nil, "", err
	}
	if !updated {
		return nil, "", model.Conflictf("争议 %s 已解决", disputeID)
	}
	var candStatus string
	switch resolution {
	case model.VerdictAccept:
		candStatus = model.CandidateAccepted
		err = s.cands.AcceptCandidateTx(dp.CandidateID, dp.EntryID, model.Timestamp())
	case model.VerdictReject:
		candStatus = model.CandidateRejected
		err = s.cands.UpdateCandidateStatus(dp.CandidateID, model.CandidateRejected, model.Timestamp())
	}
	if err != nil {
		return nil, "", err
	}
	resolved, _ := s.disputes.GetDispute(disputeID)
	return resolved, candStatus, nil
}

// List 列出争议。
func (s *Service) List(status string) ([]model.Dispute, error) {
	return s.disputes.ListDisputes(status)
}

// Get 读取争议。
func (s *Service) Get(disputeID string) (*model.Dispute, error) {
	return s.disputes.GetDispute(disputeID)
}

// CountOpen 统计未解决争议数。
func (s *Service) CountOpen() (int, error) {
	all, err := s.disputes.ListDisputes(model.DisputeOpen)
	if err != nil {
		return 0, err
	}
	return len(all), nil
}

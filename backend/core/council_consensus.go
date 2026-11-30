// PROJECT NAME: TNH-AI-V83-TRINITY-EMPIRE
// FOLDER PATH: /backend/core/
// FILE NAME: council_consensus.go

package core

import (
	"context"
	"fmt"
	"time"
)

// DebateOpinion - ความเห็นและการโต้แย้งของแต่ละ L ในห้องประชุม
type DebateOpinion struct {
	LayerID   string `json:"layer_id"`   // เช่น L2, L3, L4, L5, L9
	Approved  bool   `json:"approved"`   // ผ่านหรือไม่ผ่าน
	Critique  string `json:"critique"`   // ข้อโต้แย้งหรือจุดอ่อนที่ตรวจพบ
	Signature string `json:"signature"`  // ลายเซ็นยืนยันตัวตน
}

// WorkProposal - ซองงานที่ต้องนำเข้าสภาเพื่อเคลือบสารก่อนรันจริง
type WorkProposal struct {
	TaskID      string          `json:"task_id"`
	DraftData   string          `json:"draft_data"`
	Opinions    []DebateOpinion `json:"opinions"`
	IsSealed    bool            `json:"is_sealed"` // สถานะเคลือบสารผ่านมติสภา
	FinalDigest string          `json:"final_digest"`
}

// RunCouncilDebate - เปิดห้องประชุมให้ทุก L ถกเถียงและตรวจสอบงานก่อนส่งให้ L7/L6
func RunCouncilDebate(ctx context.Context, proposal *WorkProposal, reviewers []func(context.Context, *WorkProposal) DebateOpinion) error {
	opinionChan := make(chan DebateOpinion, len(reviewers))

	// กระจายงานให้ทุก L วิเคราะห์และแย้งพร้อมกันแบบ Parallel
	for _, reviewFn := range reviewers {
		go func(fn func(context.Context, *WorkProposal) DebateOpinion) {
			opinionChan <- fn(ctx, proposal)
		}(reviewFn)
	}

	// รวบรวมมติจากทุกฝ่าย (ห้ามมีใครคัดค้านแม้แต่เสียงเดียว)
	allApproved := true
	for i := 0; i < len(reviewers); i++ {
		select {
		case <-ctx.Done():
			return fmt.Errorf("council debate timeout: %v", ctx.Err())
		case op := <-opinionChan:
			proposal.Opinions = append(proposal.Opinions, op)
			if !op.Approved {
				allApproved = false
			}
		}
	}

	// หากมี L ใด L หนึ่งแย้ง งานจะไม่ถูกเคลือบสารและถูกตีกลับทันที
	if !allApproved {
		proposal.IsSealed = false
		return fmt.Errorf("proposal rejected by council: requires revision")
	}

	// เคลือบสารอนุมัติ (Sealed) พร้อมส่งต่อให้ L7 Execute
	proposal.IsSealed = true
	proposal.FinalDigest = fmt.Sprintf("SEALED-TNH-%d", time.Now().UnixNano())
	return nil
}

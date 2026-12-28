package agent

import "context"

// ApprovalDecision 审批决定。
type ApprovalDecision int

const (
	DecisionDecline ApprovalDecision = iota
	DecisionApprove
	DecisionAllowSession
)

// ApprovalRequest 一次写工具审批请求；SessionKey 由调用方按用户+会话计算，空串表示不可记住。
type ApprovalRequest struct {
	ID           string
	SessionKey   string
	ToolName     string
	Arguments    string
	Rememberable bool
}

// ApprovalOutcome 审批结果；Error 为业务拒绝/超时/运行结束时返回给主调用的说明性错误。
type ApprovalOutcome struct {
	Decision         ApprovalDecision
	Outcome          string // 内部值："approved" | "declined" | "timeout" | "run_ended"
	Remembered       bool
	FromSessionAllow bool
	Error            string
}

// Approver 审批协调器接口；默认实现由 server 适配 aiApprovalHub。
type Approver interface {
	RequestApproval(ctx context.Context, req ApprovalRequest) (ApprovalOutcome, error)
}

package approvals

import "app/internal/identity"

var (
	Services     = []string{"checkout", "catalogo", "notificacoes"}
	Environments = []string{"homologacao", "producao"}
)

const (
	StatusPending  = "pending"
	StatusApproved = "approved"
	StatusRejected = "rejected"
	StatusExpired  = "expired"
)

const columns = `id, service, version, environment, justification, status,
	requester_id, approver_id, requested_at, deadline, workflow_id, signal_pending`

type Approval struct {
	ID            int64   `json:"id"`
	Service       string  `json:"service"`
	Version       string  `json:"version"`
	Environment   string  `json:"environment"`
	Justification string  `json:"justification"`
	Status        string  `json:"status"`
	RequesterID   int64   `json:"requester_id"`
	ApproverID    int64   `json:"approver_id"`
	RequestedAt   int64   `json:"requested_at"`
	Deadline      int64   `json:"deadline"`
	WorkflowID    *string `json:"-"`
	SignalPending bool    `json:"-"`
}

type Event struct {
	ID          int64   `json:"id"`
	ActorID     *int64  `json:"actor_id"`
	Kind        string  `json:"kind"`
	OccurredAt  int64   `json:"occurred_at"`
	Reason      *string `json:"reason"`
	DecisionKey *string `json:"-"`
}

func (a Approval) CanDecide(user *identity.User) bool {
	return user.Role == "approver" && user.ID == a.ApproverID && user.ID != a.RequesterID
}

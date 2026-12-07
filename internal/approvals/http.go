package approvals

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/internal/identity"
)

func RegisterRoutes(router *routing.Router) {
	router.Get("/approvals", Index).Name("home")
	router.Get("/approvals/new", New)
	router.Post("/approvals", Create)
	router.Get("/approvals/{id}", Show)
	router.Post("/approvals/{id}/decision", Decide)
}

func Index(r *web.Request) *web.Response {
	user := auth.User[identity.User](r)
	query := r.URL.Query()
	var status *string
	switch value := query.Get("status"); value {
	case StatusPending, StatusApproved, StatusRejected, StatusExpired:
		status = &value
	}
	var before *int64
	if value, err := strconv.ParseInt(query.Get("before"), 10, 64); err == nil {
		before = &value
	}
	items, next, err := List(r, user.ID, status, before)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Index", inertia.Props{"approvals": items, "status": status, "next": next})
}

func New(r *web.Request) *web.Response {
	hasApprover, err := HasOtherApprover(r, auth.User[identity.User](r).ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("New", inertia.Props{"services": Services, "environments": Environments,
		"submission_key": str.UUID(), "has_approver": hasApprover})
}

func Create(r *web.Request) *web.Response {
	form, err := r.Validate[Submission]()
	if err != nil {
		return web.Fail(err)
	}
	form.Version = strings.TrimSpace(form.Version)
	form.Justification = strings.TrimSpace(form.Justification)
	if !versionPattern.MatchString(form.Version) {
		return web.Invalid("version", "Use apenas letras, números, ponto, hífen, sublinhado ou +.")
	}
	if form.Justification == "" {
		return web.Invalid("justification", "Informe a justificativa da solicitação.")
	}
	id, err := Submit(r, auth.User[identity.User](r).ID, &form)
	if db.IsNotFound(err) {
		return web.Invalid("service", "Não há outro aprovador elegível para receber a solicitação.")
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect(approvalPath(id))
}

func Show(r *web.Request) *web.Response {
	item, err := visible(r)
	if err != nil {
		return web.Fail(err)
	}
	return detail(r, item, false)
}

func Decide(r *web.Request) *web.Response {
	item, err := visible(r)
	if err != nil {
		return web.Fail(err)
	}
	user := auth.User[identity.User](r)
	if !item.CanDecide(user) {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Validate[Decision]()
	if err != nil {
		return web.Fail(err)
	}
	form.Reason = strings.TrimSpace(form.Reason)
	if form.Outcome == StatusRejected && form.Reason == "" {
		return web.Invalid("reason", "Informe por que a solicitação foi rejeitada.")
	}
	recorded, err := RecordDecision(r, item.ID, user.ID, &form)
	if err != nil {
		return web.Fail(err)
	}
	if recorded {
		return web.Redirect(approvalPath(item.ID))
	}
	item, err = visible(r)
	if err != nil {
		return web.Fail(err)
	}
	return detail(r, item, true)
}

func visible(r *web.Request) (Approval, error) {
	id, err := r.PathInt("id")
	if err != nil {
		return Approval{}, err
	}
	user := auth.User[identity.User](r)
	return Visible(r, id, user.ID)
}

func detail(r *web.Request, item Approval, conflict bool) *web.Response {
	facts, err := FactsFor(r, item.ID)
	if err != nil {
		return web.Fail(err)
	}
	events, err := EventsFor(r, item.ID)
	if err != nil {
		return web.Fail(err)
	}
	response := inertia.Render("Show", inertia.Props{
		"approval": item, "events": events, "requester": facts.Requester, "approver": facts.Approver,
		"deployed_at": facts.DeployedAt, "workflow_status": facts.WorkflowStatus,
		"can_decide": item.CanDecide(auth.User[identity.User](r)) && item.Status == StatusPending && item.Deadline > time.Now().Unix(),
		"conflict":   conflict, "decision_key": str.UUID(),
	})
	if conflict {
		return response.WithStatus(http.StatusConflict)
	}
	return response
}

func approvalPath(id int64) string {
	return fmt.Sprintf("/approvals/%d", id)
}

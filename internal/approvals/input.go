package approvals

import (
	"regexp"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

var versionPattern = regexp.MustCompile(`^[A-Za-z0-9._+-]+$`)

type Submission struct {
	Service       string `json:"service"`
	Version       string `json:"version"`
	Environment   string `json:"environment"`
	Justification string `json:"justification"`
	Key           string `json:"submission_key"`
}

func (f *Submission) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Service, rule.Required, rule.In(Services...)),
		rule.Field(&f.Version, rule.Required, rule.Max(64)),
		rule.Field(&f.Environment, rule.Required, rule.In(Environments...)),
		rule.Field(&f.Justification, rule.Required, rule.Max(1000)),
		rule.Field(&f.Key, rule.Required, rule.UUID))
}

type Decision struct {
	Outcome string `json:"outcome"`
	Reason  string `json:"reason"`
	Key     string `json:"decision_key"`
}

func (f *Decision) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Outcome, rule.Required, rule.In(StatusApproved, StatusRejected)),
		rule.Field(&f.Reason, rule.Max(1000)), rule.Field(&f.Key, rule.Required, rule.UUID))
}

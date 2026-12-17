package api

// Input checks shared by the handlers: enums, dates, required fields, currencies.

import (
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
)

var (
	projectKinds    = []string{"site", "app", "other"}
	projectStatuses = []string{"active", "paused", "done"}
	taskStatuses    = []string{"proposed", "todo", "in_progress", "done", "rejected"}
	fileKinds       = []string{"contract", "tz", "attachment"}
	clientKinds     = []string{"client", "partner"}
	currencyRe      = regexp.MustCompile(`^[A-Z]{3}$`)
)

func checkDate(field string, o store.Opt[string]) error {
	if !o.Set || o.Value == nil {
		return nil
	}
	if *o.Value == "" {
		return invalid("bad_date", field+" must be a date")
	}
	if _, err := time.Parse(time.DateOnly, *o.Value); err != nil {
		return invalid("bad_date", field+" must be a date (YYYY-MM-DD)")
	}
	return nil
}

func checkEnum(field string, o store.Opt[string], allowed []string) error {
	if o.Set && (o.Value == nil || !slices.Contains(allowed, *o.Value)) {
		return invalid("bad_"+field, field+" must be one of "+strings.Join(allowed, ", "))
	}
	return nil
}

func checkRequired(field string, o store.Opt[string], creating bool) error {
	if (creating && !o.Set) || (o.Set && (o.Value == nil || strings.TrimSpace(*o.Value) == "")) {
		return invalid(field+"_required", field+" is required")
	}
	if o.Value != nil {
		*o.Value = strings.TrimSpace(*o.Value)
	}
	return nil
}

func firstErr(errs ...error) error {
	for _, e := range errs {
		if e != nil {
			return e
		}
	}
	return nil
}

func validateProject(in store.ProjectInput, creating bool) error {
	if in.PriceCents.Set && in.PriceCents.Value != nil && *in.PriceCents.Value < 0 {
		return invalid("bad_price", "price cannot be negative")
	}
	if in.Currency.Set && (in.Currency.Value == nil || !currencyRe.MatchString(*in.Currency.Value)) {
		return invalid("bad_currency", "currency must be a 3-letter code")
	}
	if in.Kinds.Set {
		if err := checkKinds(in.Kinds); err != nil {
			return err
		}
	}
	return firstErr(
		checkRequired("name", in.Name, creating),
		checkEnum("stage", in.Stage, store.Stages),
		checkEnum("status", in.Status, projectStatuses),
		checkDate("deadline", in.Deadline),
		checkDate("payment_due", in.PaymentDue),
	)
}

func validateTask(in store.TaskInput, creating bool) error {
	if creating && (!in.ProjectID.Set || in.ProjectID.Value == nil) {
		return invalid("project_required", "project is required")
	}
	if in.ProjectID.Set && in.ProjectID.Value == nil {
		return invalid("project_required", "project is required")
	}
	if in.EstimateMinutes.Set && in.EstimateMinutes.Value != nil &&
		(*in.EstimateMinutes.Value < 0 || *in.EstimateMinutes.Value > 100*60) {
		return invalid("bad_estimate", "estimate must be between 0 and 100 hours")
	}
	if in.PriceCents.Set && (in.PriceCents.Value == nil || *in.PriceCents.Value < 0) {
		return invalid("bad_price", "price cannot be negative")
	}
	return firstErr(
		checkRequired("title", in.Title, creating),
		checkEnum("stage", in.Stage, store.Stages),
		checkEnum("status", in.Status, taskStatuses),
		checkDate("deadline", in.Deadline),
		checkDate("planned_date", in.PlannedDate),
	)
}

// checkKinds requires at least one known kind and removes duplicates.
func checkKinds(o store.Opt[[]string]) error {
	if o.Value == nil || len(*o.Value) == 0 {
		return invalid("kinds_required", "choose at least one type")
	}
	seen := map[string]bool{}
	out := (*o.Value)[:0]
	for _, k := range *o.Value {
		if !slices.Contains(projectKinds, k) {
			return invalid("bad_kinds", "kinds must be from "+strings.Join(projectKinds, ", "))
		}
		if !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	*o.Value = out
	return nil
}

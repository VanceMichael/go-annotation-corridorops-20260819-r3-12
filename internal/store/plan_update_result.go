package store

import (
	"database/sql"
	"strings"

	"corridorops/internal/fault"
)

type planUpdateResult struct {
	tenant          string
	expectedVersion int64
	changed         int64
	cause           error
}

func inspectPlanUpdate(result sql.Result, tenant string, expectedVersion int64) planUpdateResult {
	state := planUpdateResult{tenant: strings.TrimSpace(tenant), expectedVersion: expectedVersion}
	if result == nil {
		state.cause = fault.New(fault.CodeInternal, "plan.update", "missing update result")
		return state
	}
	state.changed, state.cause = result.RowsAffected()
	return state
}

func (state planUpdateResult) validate() error {
	if state.tenant == "" {
		return fault.New(fault.CodeInvalid, "plan.update", "tenant is required")
	}
	if state.expectedVersion < 1 {
		return fault.New(fault.CodeInvalid, "plan.update", "expected version must be positive")
	}
	if state.cause != nil {
		return fault.Wrap(fault.CodeInternal, "plan.update", "read update result", state.cause)
	}
	if state.changed != 1 {
		return fault.New(fault.CodeConflict, "plan.update", "record owner or version changed")
	}
	return nil
}

func requireOwnedPlanUpdate(result sql.Result, tenant string, expectedVersion int64) error {
	return inspectPlanUpdate(result, tenant, expectedVersion).validate()
}

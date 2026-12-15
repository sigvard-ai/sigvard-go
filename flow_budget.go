package sigvard

import "strconv"

// FlowBudget names the budget a call that starts flow runs expects them to run with: BudgetUsd, or
// NoBudget for a flow without one. The SDK reads the budget the flow run would have and refuses the call, before
// anything is sent, when it is another: it never spends on a budget the caller did not name.
type FlowBudget struct {
	// BudgetUsd is the budget in US dollars. Give it or NoBudget.
	BudgetUsd *float64
	// NoBudget says the flow runs without a budget.
	NoBudget bool
}

// confirmBudget refuses a call that starts a flow run when the budget the caller named is not the one it would run
// with; actual nil is no budget.
func confirmBudget(operationID string, named FlowBudget, actual *float64, what string) error {
	if err := named.check(operationID, what); err != nil {
		return err
	}
	same := (named.BudgetUsd == nil && actual == nil) ||
		(named.BudgetUsd != nil && actual != nil && *named.BudgetUsd == *actual)
	if !same {
		return invalidFor(operationID, what+" runs with a budget of "+budgetText(actual)+", not "+budgetText(named.BudgetUsd)+
			": change the budget, or name it.")
	}
	return nil
}

// check refuses a budget that is not named, or named twice.
func (b FlowBudget) check(operationID, what string) error {
	if b.BudgetUsd == nil && !b.NoBudget {
		return invalidFor(operationID, "Give budgetUsd: "+what+" spends money, so the call names its budget (NoBudget for none).")
	}
	if b.BudgetUsd != nil && b.NoBudget {
		return invalidFor(operationID, "Give budgetUsd or NoBudget, not both.")
	}
	return nil
}

// budgetText writes a budget as the refusal names it.
func budgetText(budget *float64) string {
	if budget == nil {
		return "none"
	}
	return strconv.FormatFloat(*budget, 'f', -1, 64)
}

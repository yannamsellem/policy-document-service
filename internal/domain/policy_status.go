package domain

import (
	"encoding/json"
	"fmt"
)

type PolicyStatus int

const (
	PolicyStatusPending PolicyStatus = iota + 1
	PolicyStatusProcessing
	PolicyStatusGenerated
	PolicyStatusSent
)

var (
	payoutStatusName = map[PolicyStatus]string{
		PolicyStatusPending:    "PENDING",
		PolicyStatusProcessing: "PROCESSING",
		PolicyStatusGenerated:  "GENERATED",
		PolicyStatusSent:       "SENT",
	}

	payoutStatusValue = map[string]PolicyStatus{
		"PENDING":    PolicyStatusPending,
		"PROCESSING": PolicyStatusProcessing,
		"GENERATED":  PolicyStatusGenerated,
		"SENT":       PolicyStatusSent,
	}
)

func (ps PolicyStatus) String() string {
	return payoutStatusName[ps]
}

func (ps PolicyStatus) MarshalJSON() ([]byte, error) {
	return json.Marshal(ps.String())
}

func (ps *PolicyStatus) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return err
	}

	value, ok := payoutStatusValue[name]
	if !ok {
		*ps = PolicyStatus(0)
		return fmt.Errorf("%q is not a valid policy status", name)
	}

	*ps = value

	return nil
}

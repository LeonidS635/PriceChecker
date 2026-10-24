package models

import (
	"fmt"
	"strings"
)

type Condition int

const (
	ConditionUnknown Condition = iota
	ConditionNS
	ConditionNE
	ConditionOH
	ConditionAR
	ConditionSV
	ConditionREP
)

// ParseCondition maps a portal condition label/code to Condition.
func ParseCondition(cnd string) (Condition, error) {
	switch c := strings.ToLower(strings.TrimSpace(cnd)); c {
	case "new surplus", "ns":
		return ConditionNS, nil
	case "factory new", "new", "ne":
		return ConditionNE, nil
	case "overhaul", "overhauled", "oh":
		return ConditionOH, nil
	case "as removed", "as", "ar":
		return ConditionAR, nil
	case "serviceable", "sv":
		return ConditionSV, nil
	case "repaired", "rep":
		return ConditionREP, nil
	default:
		return ConditionUnknown, fmt.Errorf("unknown condition %q", cnd)
	}
}

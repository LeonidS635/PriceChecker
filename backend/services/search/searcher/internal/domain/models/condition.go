package models

import (
	"fmt"
	"strings"
)

type ConditionCode int32

const (
	ConditionUnknown ConditionCode = iota
	ConditionNS
	ConditionNE
	ConditionOH
	ConditionAR
	ConditionSV
	ConditionREP
)

// ParseConditionCode maps a portal condition label/code to ConditionCode.
func ParseConditionCode(cnd string) (ConditionCode, error) {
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

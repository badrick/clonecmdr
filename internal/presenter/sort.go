package presenter

import (
	"strings"
	"time"
)

// pairColumn indexes the pair table columns.
type pairColumn int

const (
	pairColName pairColumn = iota
	pairColMode
	pairColSource
	pairColTarget
	pairColSchedule
	pairColNextRun
	pairColLastRun
	pairColLastType
	pairColLastTrigger
)

// comparePairs orders by column; times not set sort last in both directions.
func comparePairs(a, b PairItem, column pairColumn, desc bool) int {
	var c int
	switch column {
	case pairColName:
		c = compareFold(a.Name, b.Name)
	case pairColMode:
		c = compareFold(a.Mode, b.Mode)
	case pairColSource:
		c = compareFold(a.Source, b.Source)
	case pairColTarget:
		c = compareFold(a.Target, b.Target)
	case pairColSchedule:
		c = compareFold(a.Schedule, b.Schedule)
	case pairColNextRun:
		return compareTimes(a.NextRunAt, b.NextRunAt, desc)
	case pairColLastRun:
		return compareTimes(a.LastRunAt, b.LastRunAt, desc)
	case pairColLastType:
		c = compareFold(a.LastType, b.LastType)
	case pairColLastTrigger:
		c = compareFold(a.LastTrigger, b.LastTrigger)
	}
	if desc {
		return -c
	}
	return c
}

func compareFold(a, b string) int {
	return strings.Compare(strings.ToLower(a), strings.ToLower(b))
}

func compareTimes(a, b time.Time, desc bool) int {
	switch {
	case a.IsZero() || b.IsZero():
		return compareBool(a.IsZero(), b.IsZero())
	case desc:
		return b.Compare(a)
	default:
		return a.Compare(b)
	}
}

func compareBool(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return 1
	default:
		return -1
	}
}

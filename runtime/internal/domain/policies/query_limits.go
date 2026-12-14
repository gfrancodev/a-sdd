package policies

import "time"

const (
	queryDefaultItems     = 50
	queryMaximumItems     = 200
	queryMaximumBytes     = 32 * 1024
	queryTimeout          = 3 * time.Second
	queryOperations       = 1_000_000
	queryExpressionLength = 2048
	queryParameterLength  = 256
	queryParameterCount   = 16
)

// QueryLimits is the query policy: what one evaluation may cost and what one result may carry.
type QueryLimits struct {
	DefaultItems     int
	MaximumItems     int
	MaximumBytes     int
	Timeout          time.Duration
	Operations       int
	ExpressionLength int
	ParameterLength  int
	ParameterCount   int
}

// DefaultQueryLimits returns the limits the runtime applies to every query.
func DefaultQueryLimits() QueryLimits {
	return QueryLimits{
		DefaultItems:     queryDefaultItems,
		MaximumItems:     queryMaximumItems,
		MaximumBytes:     queryMaximumBytes,
		Timeout:          queryTimeout,
		Operations:       queryOperations,
		ExpressionLength: queryExpressionLength,
		ParameterLength:  queryParameterLength,
		ParameterCount:   queryParameterCount,
	}
}

// Items returns how many items a result may carry: what the caller asked, or what the query
// declares, or the default, never more than the maximum of the policy.
func (l QueryLimits) Items(declared int, requested int) int {
	limit := l.DefaultItems
	if declared > 0 {
		limit = declared
	}
	if requested > 0 {
		limit = requested
	}
	if limit > l.MaximumItems {
		return l.MaximumItems
	}
	return limit
}

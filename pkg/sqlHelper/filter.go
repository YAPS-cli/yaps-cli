package sqlHelper

import (
	"fmt"
	"strings"

	"gorm.io/gorm"
)

type Operator string

const (
	Eq    Operator = "="
	Neq   Operator = "!="
	Gt    Operator = ">"
	Gte   Operator = ">="
	Lt    Operator = "<"
	Lte   Operator = "<="
	In    Operator = "IN"
	NotIn Operator = "NOT IN"
	Like  Operator = "LIKE"
)

type Condition struct {
	Field    string
	Operator Operator
	Value    any
}

type Filter struct {
	conditions []Condition
	logic      string // "AND" or "OR"
	subFilters []*Filter
}

// And creates a new filter with AND logic
func And() *Filter {
	return &Filter{
		logic: "AND",
	}
}

// Or creates a new filter with OR logic
func Or() *Filter {
	return &Filter{
		logic: "OR",
	}
}

// Where adds a condition (default operator is =)
func (f *Filter) Where(field string, value any) *Filter {
	return f.AddCondition(field, Eq, value)
}

// AddCondition adds a condition with a specific operator
func (f *Filter) AddCondition(field string, operator Operator, value any) *Filter {
	f.conditions = append(f.conditions, Condition{
		Field:    field,
		Operator: operator,
		Value:    value,
	})
	return f
}

// Eq adds an equality condition
func (f *Filter) Eq(field string, value any) *Filter {
	return f.AddCondition(field, Eq, value)
}

// Neq adds a not equal condition
func (f *Filter) Neq(field string, value any) *Filter {
	return f.AddCondition(field, Neq, value)
}

// Gt adds a greater than condition
func (f *Filter) Gt(field string, value any) *Filter {
	return f.AddCondition(field, Gt, value)
}

// Gte adds a greater than or equal condition
func (f *Filter) Gte(field string, value any) *Filter {
	return f.AddCondition(field, Gte, value)
}

// Lt adds a less than condition
func (f *Filter) Lt(field string, value any) *Filter {
	return f.AddCondition(field, Lt, value)
}

// Lte adds a less than or equal condition
func (f *Filter) Lte(field string, value any) *Filter {
	return f.AddCondition(field, Lte, value)
}

// In adds an IN condition
func (f *Filter) In(field string, values any) *Filter {
	return f.AddCondition(field, In, values)
}

// NotIn adds a NOT IN condition
func (f *Filter) NotIn(field string, values any) *Filter {
	return f.AddCondition(field, NotIn, values)
}

// Like adds a LIKE condition (with % wildcards)
func (f *Filter) Like(field string, value string) *Filter {
	return f.AddCondition(field, Like, "%"+value+"%")
}

// StartsWith adds a LIKE condition for prefix matching
func (f *Filter) StartsWith(field string, value string) *Filter {
	return f.AddCondition(field, Like, value+"%")
}

// EndsWith adds a LIKE condition for suffix matching
func (f *Filter) EndsWith(field string, value string) *Filter {
	return f.AddCondition(field, Like, "%"+value)
}

// Or adds a sub-filter with OR logic
func (f *Filter) Or(subFilter *Filter) *Filter {
	f.subFilters = append(f.subFilters, subFilter)
	return f
}

// Apply applies the filter to a GORM query
func (f *Filter) Apply(db *gorm.DB) *gorm.DB {
	if len(f.conditions) == 0 && len(f.subFilters) == 0 {
		return db
	}

	return db.Where(f.Build())
}

// Build returns the WHERE clause as a string and arguments
func (f *Filter) Build() (string, []any) {
	if len(f.conditions) == 0 && len(f.subFilters) == 0 {
		return "", []any{}
	}

	var parts []string
	var args []any

	// Build conditions
	for _, cond := range f.conditions {
		clause, value := f.buildCondition(cond)
		parts = append(parts, clause)
		if value != nil {
			args = append(args, value...)
		}
	}

	// Build sub-filters
	for _, subFilter := range f.subFilters {
		subClause, subArgs := subFilter.Build()
		if subClause != "" {
			parts = append(parts, "("+subClause+")")
			args = append(args, subArgs...)
		}
	}

	return strings.Join(parts, " "+f.logic+" "), args
}

func (f *Filter) buildCondition(cond Condition) (string, []any) {
	switch cond.Operator {
	case In, NotIn:
		return fmt.Sprintf("%s %s (?)", cond.Field, cond.Operator), []any{cond.Value}
	case Like:
		return fmt.Sprintf("%s %s ?", cond.Field, cond.Operator), []any{cond.Value}
	default:
		return fmt.Sprintf("%s %s ?", cond.Field, cond.Operator), []any{cond.Value}
	}
}

// String returns a string representation of the filter
func (f *Filter) String() string {
	clause, _ := f.Build()
	return clause
}

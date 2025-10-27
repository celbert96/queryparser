package queryparser

import "fmt"

type IQueryCondition interface {
	String() string
}

type Condition struct {
	Field    string
	Operator string
	Value    string
}

func NewCondition(field, operator, value string) *Condition {
	return &Condition{
		Field:    field,
		Operator: operator,
		Value:    value,
	}
}

func (c *Condition) String() string {
	return fmt.Sprintf("%s %s %s", c.Field, c.Operator, c.Value)
}

type ConditionListNode struct {
	Next     *ConditionListNode
	Operator *string
	Value    IQueryCondition
}

func NewConditionListNode() *ConditionListNode {
	return &ConditionListNode{
		Operator: nil,
		Value:    nil,
		Next:     nil,
	}
}

func NewConditionListNodeWithValue(value IQueryCondition) *ConditionListNode {
	return &ConditionListNode{
		Operator: nil,
		Value:    value,
		Next:     nil,
	}
}

func NewConditionListNodeWithOperator(operator string, value IQueryCondition) *ConditionListNode {
	return &ConditionListNode{
		Operator: &operator,
		Value:    value,
		Next:     nil,
	}
}

func NewConditionListNodeFull(next *ConditionListNode, operator string, value IQueryCondition) *ConditionListNode {
	return &ConditionListNode{
		Next:     next,
		Operator: &operator,
		Value:    value,
	}
}

type ConditionGroup struct {
	Conditions *ConditionListNode
}

func NewConditionGroup() *ConditionGroup {
	return &ConditionGroup{
		Conditions: NewConditionListNode(),
	}
}

func (cg *ConditionGroup) String() string {
	result := "ConditionGroup: {"
	current := cg.Conditions
	for current != nil {
		if current.Value != nil {
			result += current.Value.String()
		}
		current = current.Next
	}
	result += "}"
	return result
}

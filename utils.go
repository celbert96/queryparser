package queryparser

import "fmt"

func PrintTree(node *ConditionListNode) {
	printTreeWithIndent(node, 0)
}

func printTreeWithIndent(node *ConditionListNode, indent int) {
	current := node
	for current != nil {
		if current.Value != nil {
			fmt.Printf("%s%s\n", getIndentString(indent), current.Value.String())

			if group, ok := current.Value.(*ConditionGroup); ok {
				printTreeWithIndent(group.Conditions, indent+1)
			}
		}
		if current.Operator != nil {
			fmt.Printf("%sOperator: %s\n", getIndentString(indent), *current.Operator)
		}
		current = current.Next
	}
}

func getIndentString(indent int) string {
	result := ""
	for i := 0; i < indent; i++ {
		result += "  "
	}
	return result
}

func WalkTree(node *ConditionListNode, visitor func(condition IQueryCondition, operator *string)) {
	current := node
	for current != nil {
		if current.Value != nil {
			visitor(current.Value, current.Operator)

			if group, ok := current.Value.(*ConditionGroup); ok {
				WalkTree(group.Conditions, visitor)
			}
		}
		current = current.Next
	}
}

func CountConditions(node *ConditionListNode) int {
	count := 0
	WalkTree(node, func(condition IQueryCondition, operator *string) {
		if _, ok := condition.(*Condition); !ok {
			count++
		}
	})
	return count
}

func GetAllFields(node *ConditionListNode) []string {
	fieldSet := make(map[string]bool)
	var fields []string

	WalkTree(node, func(condition IQueryCondition, operator *string) {
		if cond, ok := condition.(*Condition); ok {
			if !fieldSet[cond.Field] {
				fieldSet[cond.Field] = true
				fields = append(fields, cond.Field)
			}
		}
	})

	return fields
}

func ToSQL(node *ConditionListNode) string {
	var result string
	current := node

	for current != nil {
		if current.Value != nil {
			if group, ok := current.Value.(*ConditionGroup); ok {
				result += "(" + ToSQL(group.Conditions) + ")"
			} else if cond, ok := current.Value.(*Condition); ok {
				operator := cond.Operator
				if operator == "like" {
					operator = "LIKE"
				} else if operator == "notlike" {
					operator = "NOT LIKE"
				}
				result += fmt.Sprintf("%s %s '%s'", cond.Field, operator, cond.Value)
			}
		}

		if current.Operator != nil {
			if *current.Operator == "and" {
				result += " AND "
			} else if *current.Operator == "or" {
				result += " OR "
			}
		}

		current = current.Next
	}
	return result
}

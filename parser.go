package queryparser

import (
	"errors"
	"strings"
)

func ParseQueryString(queryString string) (*ConditionListNode, error) {
	if queryString == "" {
		return nil, errors.New("empty query string")
	}

	tokens, err := tokenizeQuery(queryString)
	if err != nil {
		return nil, err
	}

	queue := &TokenQueue{tokens: tokens, index: 0}

	root := NewConditionListNode()
	firstNode, err := parseOrExpression(queue)
	if err != nil {
		return nil, err
	}

	root.Next = firstNode
	return root, nil
}

type TokenQueue struct {
	tokens []string
	index  int
}

func (q *TokenQueue) IsEmpty() bool {
	return q.index >= len(q.tokens)
}

func (q *TokenQueue) Peek() string {
	if q.IsEmpty() {
		return ""
	}

	return q.tokens[q.index]
}

func (q *TokenQueue) Remove() string {
	if q.IsEmpty() {
		return ""
	}

	token := q.tokens[q.index]
	q.index++
	return token
}

func (q *TokenQueue) Size() int {
	return len(q.tokens) - q.index
}

func parseOrExpression(tokens *TokenQueue) (*ConditionListNode, error) {
	left, err := parseAndExpression(tokens)
	if err != nil {
		return nil, err
	}

	for !tokens.IsEmpty() && tokens.Peek() == "or" {
		operator := tokens.Remove()
		right, err := parseAndExpression(tokens)
		if err != nil {
			return nil, err
		}

		current := left
		for current.Next != nil {
			current = current.Next
		}
		current.Operator = &operator
		current.Next = right
	}

	return left, nil
}

func parseAndExpression(tokens *TokenQueue) (*ConditionListNode, error) {
	left, err := parsePrimary(tokens)
	if err != nil {
		return nil, err
	}

	for !tokens.IsEmpty() && tokens.Peek() == "and" {
		operator := tokens.Remove()
		right, err := parsePrimary(tokens)
		if err != nil {
			return nil, err
		}

		current := left
		for current.Next != nil {
			current = current.Next
		}
		current.Operator = &operator
		current.Next = right
	}

	return left, nil
}

func parsePrimary(tokens *TokenQueue) (*ConditionListNode, error) {
	if tokens.IsEmpty() {
		return nil, errors.New("unexpected end of tokens")
	}

	if tokens.Peek() == "(" {
		tokens.Remove()

		group := NewConditionGroup()
		groupContent, err := parseOrExpression(tokens)
		if err != nil {
			return nil, err
		}
		group.Conditions.Next = groupContent

		if tokens.IsEmpty() || tokens.Peek() != ")" {
			return nil, errors.New("expected closing parenthesis")
		}
		tokens.Remove()
		return NewConditionListNodeWithValue(group), nil
	}

	if tokens.Size() >= 3 {
		field := tokens.Remove()
		operator := tokens.Remove()
		value := tokens.Remove()

		validOperators := map[string]bool{
			"=":       true,
			"!=":      true,
			"<":       true,
			">":       true,
			"<=":      true,
			">=":      true,
			"like":    true,
			"notlike": true,
		}

		if !validOperators[operator] {
			return nil, errors.New("invalid operator")
		}

		condition := NewCondition(field, operator, value)
		return NewConditionListNodeWithValue(condition), nil
	}

	return nil, errors.New("invalid query format")
}

func tokenizeQuery(queryString string) ([]string, error) {
	var tokens []string
	var token strings.Builder
	inQuotes := false

	queryString = strings.TrimSpace(queryString)
	queryString = strings.ReplaceAll(queryString, "(", " ( ")
	queryString = strings.ReplaceAll(queryString, ")", " ) ")

	for _, c := range queryString {
		if c == '"' {
			inQuotes = !inQuotes
			if !inQuotes && token.Len() > 0 {
				tokens = append(tokens, token.String())
				token.Reset()
			}
		} else if isWhitespace(c) && !inQuotes {
			if token.Len() > 0 {
				tokens = append(tokens, token.String())
				token.Reset()
			}
		} else {
			token.WriteRune(c)
		}
	}

	if token.Len() > 0 {
		tokens = append(tokens, token.String())
	}

	return tokens, nil
}

func isWhitespace(c rune) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

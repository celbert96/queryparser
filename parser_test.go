package queryparser

import (
	"testing"
)

// Test ParseQueryString function
func TestParseQueryString(t *testing.T) {
	tests := []struct {
		name        string
		query       string
		expectError bool
		errorMsg    string
	}{
		{
			name:        "Empty query string",
			query:       "",
			expectError: true,
			errorMsg:    "empty query string",
		},
		{
			name:        "Simple condition",
			query:       "name = John",
			expectError: false,
		},
		{
			name:        "AND condition",
			query:       "name = John and age > 25",
			expectError: false,
		},
		{
			name:        "OR condition",
			query:       "name = John or name = Jane",
			expectError: false,
		},
		{
			name:        "Mixed AND/OR",
			query:       "name = John and age > 25 or status = active",
			expectError: false,
		},
		{
			name:        "With parentheses",
			query:       "(name = John and age > 25) or status = active",
			expectError: false,
		},
		{
			name:        "Nested parentheses",
			query:       "((name = John and age > 25) or status = active) and country = US",
			expectError: false,
		},
		{
			name:        "Quoted value with spaces",
			query:       `name = "John Doe"`,
			expectError: false,
		},
		{
			name:        "Invalid operator",
			query:       "name invalid John",
			expectError: true,
			errorMsg:    "invalid operator",
		},
		{
			name:        "Missing closing parenthesis",
			query:       "(name = John",
			expectError: true,
			errorMsg:    "expected closing parenthesis",
		},
		{
			name:        "All comparison operators",
			query:       "a = 1 and b != 2 and c < 3 and d > 4 and e <= 5 and f >= 6",
			expectError: false,
		},
		{
			name:        "Like operator",
			query:       "name like John",
			expectError: false,
		},
		{
			name:        "NotLike operator",
			query:       "name notlike John",
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ParseQueryString(tt.query)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
				if tt.errorMsg != "" && err.Error() != tt.errorMsg {
					t.Errorf("Expected error message '%s', got '%s'", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if result == nil {
					t.Errorf("Expected result but got nil")
				}
			}
		})
	}
}

// Test tokenizeQuery function
func TestTokenizeQuery(t *testing.T) {
	tests := []struct {
		name     string
		query    string
		expected []string
	}{
		{
			name:     "Simple query",
			query:    "name = John",
			expected: []string{"name", "=", "John"},
		},
		{
			name:     "Query with AND",
			query:    "name = John and age > 25",
			expected: []string{"name", "=", "John", "and", "age", ">", "25"},
		},
		{
			name:     "Query with parentheses",
			query:    "(name = John)",
			expected: []string{"(", "name", "=", "John", ")"},
		},
		{
			name:     "Query with quoted value",
			query:    `name = "John Doe"`,
			expected: []string{"name", "=", "John Doe"},
		},
		{
			name:     "Query with extra spaces",
			query:    "  name  =  John  ",
			expected: []string{"name", "=", "John"},
		},
		{
			name:     "Query with tabs and newlines",
			query:    "name\t=\nJohn",
			expected: []string{"name", "=", "John"},
		},
		{
			name:     "Complex query",
			query:    "(name = John and age > 25) or status = active",
			expected: []string{"(", "name", "=", "John", "and", "age", ">", "25", ")", "or", "status", "=", "active"},
		},
		{
			name:     "Quoted value with spaces in complex query",
			query:    `name = "John Doe" and city = "New York"`,
			expected: []string{"name", "=", "John Doe", "and", "city", "=", "New York"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := tokenizeQuery(tt.query)
			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if len(tokens) != len(tt.expected) {
				t.Errorf("Expected %d tokens, got %d. Expected: %v, Got: %v",
					len(tt.expected), len(tokens), tt.expected, tokens)
				return
			}

			for i, token := range tokens {
				if token != tt.expected[i] {
					t.Errorf("Token %d: expected '%s', got '%s'", i, tt.expected[i], token)
				}
			}
		})
	}
}

// Test TokenQueue methods
func TestTokenQueue(t *testing.T) {
	t.Run("IsEmpty on empty queue", func(t *testing.T) {
		queue := &TokenQueue{tokens: []string{}, index: 0}
		if !queue.IsEmpty() {
			t.Errorf("Expected queue to be empty")
		}
	})

	t.Run("IsEmpty on non-empty queue", func(t *testing.T) {
		queue := &TokenQueue{tokens: []string{"a", "b"}, index: 0}
		if queue.IsEmpty() {
			t.Errorf("Expected queue to not be empty")
		}
	})

	t.Run("IsEmpty after consuming all tokens", func(t *testing.T) {
		queue := &TokenQueue{tokens: []string{"a"}, index: 1}
		if !queue.IsEmpty() {
			t.Errorf("Expected queue to be empty")
		}
	})

	t.Run("Peek returns current token", func(t *testing.T) {
		queue := &TokenQueue{tokens: []string{"a", "b", "c"}, index: 0}
		if queue.Peek() != "a" {
			t.Errorf("Expected 'a', got '%s'", queue.Peek())
		}
		// Peek should not advance the index
		if queue.Peek() != "a" {
			t.Errorf("Expected 'a' again, got '%s'", queue.Peek())
		}
	})

	t.Run("Peek on empty queue", func(t *testing.T) {
		queue := &TokenQueue{tokens: []string{}, index: 0}
		if queue.Peek() != "" {
			t.Errorf("Expected empty string, got '%s'", queue.Peek())
		}
	})

	t.Run("Remove advances index", func(t *testing.T) {
		queue := &TokenQueue{tokens: []string{"a", "b", "c"}, index: 0}
		if queue.Remove() != "a" {
			t.Errorf("Expected 'a'")
		}
		if queue.Remove() != "b" {
			t.Errorf("Expected 'b'")
		}
		if queue.Remove() != "c" {
			t.Errorf("Expected 'c'")
		}
	})

	t.Run("Remove on empty queue", func(t *testing.T) {
		queue := &TokenQueue{tokens: []string{}, index: 0}
		if queue.Remove() != "" {
			t.Errorf("Expected empty string")
		}
	})

	t.Run("Size returns correct count", func(t *testing.T) {
		queue := &TokenQueue{tokens: []string{"a", "b", "c"}, index: 0}
		if queue.Size() != 3 {
			t.Errorf("Expected size 3, got %d", queue.Size())
		}
		queue.Remove()
		if queue.Size() != 2 {
			t.Errorf("Expected size 2, got %d", queue.Size())
		}
	})
}

// Test parseOrExpression
func TestParseOrExpression(t *testing.T) {
	t.Run("Single condition", func(t *testing.T) {
		tokens := &TokenQueue{tokens: []string{"name", "=", "John"}, index: 0}
		result, err := parseOrExpression(tokens)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		if result == nil || result.Value == nil {
			t.Errorf("Expected valid result")
		}
	})

	t.Run("Two conditions with OR", func(t *testing.T) {
		tokens := &TokenQueue{tokens: []string{"name", "=", "John", "or", "name", "=", "Jane"}, index: 0}
		result, err := parseOrExpression(tokens)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		if result == nil {
			t.Errorf("Expected valid result")
			return
		}

		// Check first condition
		if result.Value == nil {
			t.Errorf("Expected first value")
		}

		// Check operator
		if result.Operator == nil || *result.Operator != "or" {
			t.Errorf("Expected 'or' operator")
		}

		// Check second condition
		if result.Next == nil || result.Next.Value == nil {
			t.Errorf("Expected second value")
		}
	})

	t.Run("Multiple OR conditions", func(t *testing.T) {
		tokens := &TokenQueue{
			tokens: []string{"a", "=", "1", "or", "b", "=", "2", "or", "c", "=", "3"},
			index:  0,
		}
		result, err := parseOrExpression(tokens)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		if result == nil {
			t.Errorf("Expected valid result")
			return
		}

		// Count nodes
		count := 0
		current := result
		for current != nil {
			if current.Value != nil {
				count++
			}
			current = current.Next
		}
		if count != 3 {
			t.Errorf("Expected 3 conditions, got %d", count)
		}
	})

	t.Run("Error on empty tokens", func(t *testing.T) {
		tokens := &TokenQueue{tokens: []string{}, index: 0}
		_, err := parseOrExpression(tokens)
		if err == nil {
			t.Errorf("Expected error for empty tokens")
		}
	})
}

// Test parseAndExpression
func TestParseAndExpression(t *testing.T) {
	t.Run("Single condition", func(t *testing.T) {
		tokens := &TokenQueue{tokens: []string{"name", "=", "John"}, index: 0}
		result, err := parseAndExpression(tokens)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		if result == nil || result.Value == nil {
			t.Errorf("Expected valid result")
		}
	})

	t.Run("Two conditions with AND", func(t *testing.T) {
		tokens := &TokenQueue{tokens: []string{"name", "=", "John", "and", "age", ">", "25"}, index: 0}
		result, err := parseAndExpression(tokens)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		if result == nil {
			t.Errorf("Expected valid result")
			return
		}

		// Check first condition
		if result.Value == nil {
			t.Errorf("Expected first value")
		}

		// Check operator
		if result.Operator == nil || *result.Operator != "and" {
			t.Errorf("Expected 'and' operator")
		}

		// Check second condition
		if result.Next == nil || result.Next.Value == nil {
			t.Errorf("Expected second value")
		}
	})

	t.Run("Multiple AND conditions", func(t *testing.T) {
		tokens := &TokenQueue{
			tokens: []string{"a", "=", "1", "and", "b", "=", "2", "and", "c", "=", "3"},
			index:  0,
		}
		result, err := parseAndExpression(tokens)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		if result == nil {
			t.Errorf("Expected valid result")
			return
		}

		// Count nodes
		count := 0
		current := result
		for current != nil {
			if current.Value != nil {
				count++
			}
			current = current.Next
		}
		if count != 3 {
			t.Errorf("Expected 3 conditions, got %d", count)
		}
	})
}

// Test parsePrimary
func TestParsePrimary(t *testing.T) {
	t.Run("Simple condition", func(t *testing.T) {
		tokens := &TokenQueue{tokens: []string{"name", "=", "John"}, index: 0}
		result, err := parsePrimary(tokens)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		if result == nil || result.Value == nil {
			t.Errorf("Expected valid result")
		}
	})

	t.Run("All valid operators", func(t *testing.T) {
		operators := []string{"=", "!=", "<", ">", "<=", ">=", "like", "notlike"}
		for _, op := range operators {
			tokens := &TokenQueue{tokens: []string{"field", op, "value"}, index: 0}
			result, err := parsePrimary(tokens)
			if err != nil {
				t.Errorf("Unexpected error for operator '%s': %v", op, err)
			}
			if result == nil || result.Value == nil {
				t.Errorf("Expected valid result for operator '%s'", op)
			}
		}
	})

	t.Run("Invalid operator", func(t *testing.T) {
		tokens := &TokenQueue{tokens: []string{"name", "invalid", "John"}, index: 0}
		_, err := parsePrimary(tokens)
		if err == nil {
			t.Errorf("Expected error for invalid operator")
		}
	})

	t.Run("Grouped expression with parentheses", func(t *testing.T) {
		tokens := &TokenQueue{tokens: []string{"(", "name", "=", "John", ")"}, index: 0}
		result, err := parsePrimary(tokens)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		if result == nil || result.Value == nil {
			t.Errorf("Expected valid result")
		}
		// The value should be a ConditionGroup
		if _, ok := result.Value.(*ConditionGroup); !ok {
			t.Errorf("Expected ConditionGroup, got %T", result.Value)
		}
	})

	t.Run("Missing closing parenthesis", func(t *testing.T) {
		tokens := &TokenQueue{tokens: []string{"(", "name", "=", "John"}, index: 0}
		_, err := parsePrimary(tokens)
		if err == nil {
			t.Errorf("Expected error for missing closing parenthesis")
		}
		if err.Error() != "expected closing parenthesis" {
			t.Errorf("Expected 'expected closing parenthesis' error, got: %v", err)
		}
	})

	t.Run("Empty tokens", func(t *testing.T) {
		tokens := &TokenQueue{tokens: []string{}, index: 0}
		_, err := parsePrimary(tokens)
		if err == nil {
			t.Errorf("Expected error for empty tokens")
		}
	})

	t.Run("Insufficient tokens", func(t *testing.T) {
		tokens := &TokenQueue{tokens: []string{"name", "="}, index: 0}
		_, err := parsePrimary(tokens)
		if err == nil {
			t.Errorf("Expected error for insufficient tokens")
		}
	})

	t.Run("Nested parentheses", func(t *testing.T) {
		tokens := &TokenQueue{
			tokens: []string{"(", "(", "name", "=", "John", ")", ")"},
			index:  0,
		}
		result, err := parsePrimary(tokens)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		if result == nil || result.Value == nil {
			t.Errorf("Expected valid result")
		}
	})
}

// Test isWhitespace
func TestIsWhitespace(t *testing.T) {
	tests := []struct {
		char     rune
		expected bool
	}{
		{' ', true},
		{'\t', true},
		{'\n', true},
		{'\r', true},
		{'a', false},
		{'1', false},
		{'_', false},
		{'=', false},
	}

	for _, tt := range tests {
		t.Run(string(tt.char), func(t *testing.T) {
			result := isWhitespace(tt.char)
			if result != tt.expected {
				t.Errorf("isWhitespace(%q) = %v, expected %v", tt.char, result, tt.expected)
			}
		})
	}
}

// Integration tests
func TestIntegrationScenarios(t *testing.T) {
	t.Run("Complex query with mixed operators", func(t *testing.T) {
		query := "(name = John and age > 25) or (status = active and country = US)"
		result, err := ParseQueryString(query)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		if result == nil {
			t.Errorf("Expected valid result")
		}
	})

	t.Run("Query with like operator", func(t *testing.T) {
		query := "name like John and email like @example.com"
		result, err := ParseQueryString(query)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		if result == nil {
			t.Errorf("Expected valid result")
		}
	})

	t.Run("Query with all comparison operators", func(t *testing.T) {
		query := "a = 1 and b != 2 and c < 3 and d > 4 and e <= 5 and f >= 6"
		result, err := ParseQueryString(query)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		if result == nil {
			t.Errorf("Expected valid result")
		}
	})

	t.Run("Deeply nested parentheses", func(t *testing.T) {
		query := "((a = 1 and b = 2) or (c = 3 and d = 4)) and e = 5"
		result, err := ParseQueryString(query)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		if result == nil {
			t.Errorf("Expected valid result")
		}
	})

	t.Run("Query with quoted values containing special characters", func(t *testing.T) {
		query := `name = "John Doe" and address = "123 Main St, Apt 4B"`
		result, err := ParseQueryString(query)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		if result == nil {
			t.Errorf("Expected valid result")
		}
	})
}

# Query Parser

A Go package for parsing query strings into structured condition trees with support for complex boolean expressions.

## Features

- Parse query strings with multiple conditions
- Support for boolean operators: `and`, `or`
- Support for comparison operators: `=`, `!=`, `<`, `>`, `<=`, `>=`, `like`, `notlike`
- Parentheses for grouping conditions
- Quoted values with spaces
- SQL generation from parsed queries
- Tree traversal utilities

## Installation

```bash
go get github.com/celbert96/queryparser
```


## Usage

### Basic Example

```go
package main

import (
    "fmt"
    "github.com/yourusername/queryparser"
)

func main() {
    query := "name = John and age > 25"
    result, err := queryparser.ParseQueryString(query)
    if err != nil {
        panic(err)
    }
    
    // Print the parsed tree
    queryparser.PrintTree(result)
}
```

### Complex Query with Grouping

```go
query := "(name = John and age > 25) or (status = active and country = US)"
result, err := queryparser.ParseQueryString(query)
if err != nil {
    panic(err)
}

// Convert to SQL
sql := queryparser.ToSQL(result)
fmt.Println(sql) // Output: (name = 'John' AND age > '25') OR (status = 'active' AND country = 'US')
```

### Working with Parsed Results

```go
// Count conditions
count := queryparser.CountConditions(result)
fmt.Printf("Total conditions: %d\n", count)

// Get all fields used in the query
fields := queryparser.GetAllFields(result)
fmt.Printf("Fields: %v\n", fields)

// Walk the tree with a custom visitor
queryparser.WalkTree(result, func(condition queryparser.IQueryCondition, operator *string) {
    if cond, ok := condition.(*queryparser.Condition); ok {
        fmt.Printf("Field: %s, Operator: %s, Value: %s\n", 
            cond.Field, cond.Operator, cond.Value)
    }
})
```

## Supported Operators

### Comparison Operators
- `=` - Equal
- `!=` - Not equal
- `<` - Less than
- `>` - Greater than
- `<=` - Less than or equal
- `>=` - Greater than or equal
- `like` - Pattern matching
- `notlike` - Negative pattern matching

### Boolean Operators
- `and` - Logical AND
- `or` - Logical OR

## Query Syntax

### Simple Condition
```
field = value
```

### Multiple Conditions
```
name = John and age > 25
```

### Grouping with Parentheses
```
(name = John or name = Jane) and status = active
```

### Quoted Values
```
name = "John Doe" and city = "New York"
```

### Complex Nested Queries
```
((category = electronics and price < 100) or (category = books and price < 50)) and in_stock = true
```

## API Reference

### ParseQueryString

```go
func ParseQueryString(query string) (*ConditionListNode, error)
```

Parses a query string and returns the root of the condition tree.

### PrintTree

```go
func PrintTree(node *ConditionListNode)
```

Prints the condition tree in a human-readable format.

### ToSQL

```go
func ToSQL(node *ConditionListNode) string
```

Converts the parsed condition tree to SQL WHERE clause syntax.

### WalkTree

```go
func WalkTree(node *ConditionListNode, visitor func(condition IQueryCondition, operator *string))
```

Traverses the condition tree and calls the visitor function for each condition.

### CountConditions

```go
func CountConditions(node *ConditionListNode) int
```

Returns the total number of conditions in the tree.

### GetAllFields

```go
func GetAllFields(node *ConditionListNode) []string
```

Returns a list of all unique field names used in the query.

## Types

### Condition

```go
type Condition struct {
    Field    string
    Operator string
    Value    string
}
```

Represents a single comparison condition.

### ConditionGroup

```go
type ConditionGroup struct {
    Conditions *ConditionListNode
}
```

Represents a group of conditions (typically enclosed in parentheses).

### ConditionListNode

```go
type ConditionListNode struct {
    Next     *ConditionListNode
    Operator *string
    Value    IQueryCondition
}
```

A node in the linked list of conditions.

## Testing

Run tests:
```bash
go test
```

Run tests with coverage:
```bash
go test -cover
```

Generate coverage report:
```bash
go test -coverprofile=coverage.out
go tool cover -html=coverage.out
```


## Roadmap

- [ ] Add support for IN operator
- [ ] Add support for BETWEEN operator
- [ ] Add support for NULL checks


# Where

A Go package providing functional predicate utilities for string testing.

## Installation

```bash
go get github.com/mlwelles/where
```

## Usage

```go
import "github.com/mlwelles/where"

// Test if string is empty
isEmpty := where.IsEmpty()
result := isEmpty("") // returns true

// Test if string matches regex
re := regexp.MustCompile(`\d+`)
matches := where.Matches(re)
result = matches("123") // returns true

// Combine predicates
notEmptyAndNumeric := where.All(where.NotEmpty(), where.Matches(re))
result = notEmptyAndNumeric("123") // returns true
```

## Functions

- `IsEmpty()` - Returns a predicate that tests if a string is empty
- `NotEmpty()` - Returns a predicate that tests if a string is not empty
- `Matches(re *regexp.Regexp)` - Returns a predicate that tests if a string matches a regex
- `MatchesAll(regexps []*regexp.Regexp)` - Returns a predicate that tests if a string matches all regexes
- `MatchesAny(regexps []*regexp.Regexp)` - Returns a predicate that tests if a string matches any regex
- `Equal(s string)` - Returns a predicate that tests if a string equals another string
- `NotEqual(s string)` - Returns a predicate that tests if a string does not equal another string
- `Contains(substr string)` - Returns a predicate that tests if a string contains a substring
- `All(predicates...)` - Returns a predicate that tests if all predicates are true
- `Any(predicates...)` - Returns a predicate that tests if any predicate is true
- `Not(predicate)` - Returns a predicate that negates another predicate
package where

import (
	"regexp"
	"testing"
)

func TestIsEmpty(t *testing.T) {
	isEmpty := IsEmpty()
	if !isEmpty("") {
		t.Error("Expected empty string to be empty")
	}
	if isEmpty("test") {
		t.Error("Expected non-empty string to not be empty")
	}
}

func TestNotEmpty(t *testing.T) {
	notEmpty := NotEmpty()
	if notEmpty("") {
		t.Error("Expected empty string to not be not-empty")
	}
	if !notEmpty("test") {
		t.Error("Expected non-empty string to be not-empty")
	}
}

func TestMatches(t *testing.T) {
	re := regexp.MustCompile(`\d+`)
	matches := Matches(re)
	if !matches("123") {
		t.Error("Expected '123' to match digit regex")
	}
	if matches("abc") {
		t.Error("Expected 'abc' to not match digit regex")
	}
}

func TestEqual(t *testing.T) {
	equals := Equal("test")
	if !equals("test") {
		t.Error("Expected 'test' to equal 'test'")
	}
	if equals("other") {
		t.Error("Expected 'other' to not equal 'test'")
	}
}

func TestNotEqual(t *testing.T) {
	notEquals := NotEqual("test")
	if notEquals("test") {
		t.Error("Expected 'test' to not be not-equal to 'test'")
	}
	if !notEquals("other") {
		t.Error("Expected 'other' to be not-equal to 'test'")
	}
}

func TestAll(t *testing.T) {
	re := regexp.MustCompile(`\d+`)
	allPredicates := All(NotEmpty(), Matches(re))

	if !allPredicates("123") {
		t.Error("Expected '123' to pass all predicates (not empty and matches digits)")
	}
	if allPredicates("") {
		t.Error("Expected empty string to fail all predicates")
	}
	if allPredicates("abc") {
		t.Error("Expected 'abc' to fail all predicates (doesn't match digits)")
	}
}

func TestAny(t *testing.T) {
	anyPredicates := Any(Equal("test"), Equal("example"))

	if !anyPredicates("test") {
		t.Error("Expected 'test' to pass any predicates")
	}
	if !anyPredicates("example") {
		t.Error("Expected 'example' to pass any predicates")
	}
	if anyPredicates("other") {
		t.Error("Expected 'other' to fail any predicates")
	}
}
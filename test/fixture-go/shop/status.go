package main

import (
	"net/http"
	"strings"

	"example.com/missing/other/v2"
)

// status reads a field of a type of another package: the external is the type (FR-112).
func status(r *http.Response) int { return r.StatusCode }

// replace calls a method of a type of another package: the external is the type.
func replace(s string) string { return strings.NewReplacer("a", "b").Replace(s) }

// versioned uses a missing module whose import path ends in a major version (FR-109).
var versioned = other.Name

package main

import (
	"net/http"
	"strings"

	"example.com/missing/api/v1"
	"example.com/missing/other/v2"
	"example.com/shop/build"
	"example.com/util"
)

// status reads a field of a type of another package: the external is the type (FR-112).
func status(r *http.Response) int { return r.StatusCode }

// replace calls a method of a type of another package: the external is the type.
func replace(s string) string { return strings.NewReplacer("a", "b").Replace(s) }

// versioned uses a missing module whose import path ends in a major version (FR-109).
var versioned = other.Name

// run calls a package in a folder named build (FR-110) and a function held in a variable (FR-112).
func run() {
	build.Run()
	util.Handler()
}

// typo names a function its package does not have: a type error, but strings resolved, so no hint.
func typo() bool { return strings.Contans("ab", "a") }

// pod uses a missing package whose name v1 is its last path element, as k8s.io/api/core/v1 (FR-109).
func pod() string { return v1.Default }

// RequestPtr is an alias of a pointer type of another package.
type RequestPtr = *http.Request

// method reads a field through the alias: the field's type is http.Request (FR-112).
func method(r RequestPtr) string { return r.Method }

package main

import "time"

// TestResult holds the outcome of a single test
type TestResult struct {
	TestCase TestCase
	Passed   bool
	ErrorMsg string
	Duration time.Duration
}

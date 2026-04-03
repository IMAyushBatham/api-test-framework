package main

// TestCase represents a single API test
type TestCase struct {
	Name           string `yaml:"name"`
	URL            string `yaml:"url"`
	Method         string `yaml:"method"`
	Body           string `yaml:"body"`
	ExpectedStatus int    `yaml:"expected_status"`
	ExpectContains string `yaml:"expect_contains"`
}

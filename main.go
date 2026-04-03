package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

func main() {
	fmt.Println("API Test Framework - Starting...")
	fmt.Println("================================")

	// Step 1: Read the tests.yaml file
	data, err := os.ReadFile("tests.yaml")
	if err != nil {
		fmt.Println("ERROR: Could not read tests.yaml:", err)
		return
	}

	// Step 2: Parse YAML into a slice of TestCase
	var testCases []TestCase
	err = yaml.Unmarshal(data, &testCases)
	if err != nil {
		fmt.Println("ERROR: Could not parse tests.yaml:", err)
		return
	}

	// Step 3: Run each test and collect results
	var results []TestResult
	for _, tc := range testCases {
		result := runTest(tc)
		results = append(results, result)
	}

	// Step 4: Print summary
	passed := 0
	failed := 0
	for _, r := range results {
		if r.Passed {
			passed++
		} else {
			failed++
		}
	}

	fmt.Println("================================")
	fmt.Printf("Results: %d passed, %d failed\n", passed, failed)
	generateReport(results)
}

func runTest(tc TestCase) TestResult {
	start := time.Now()

	var resp *http.Response
	var err error

	if tc.Method == "POST" {
		bodyReader := strings.NewReader(tc.Body)
		resp, err = http.Post(tc.URL, "application/json", bodyReader)
	} else {
		resp, err = http.Get(tc.URL)
	}

	duration := time.Since(start)

	if err != nil {
		msg := fmt.Sprintf("Could not reach URL: %v", err)
		fmt.Printf("❌ FAIL  | %-35s | %v\n", tc.Name, msg)
		return TestResult{TestCase: tc, Passed: false, ErrorMsg: msg, Duration: duration}
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != tc.ExpectedStatus {
		msg := fmt.Sprintf("Expected status %d, got %d", tc.ExpectedStatus, resp.StatusCode)
		fmt.Printf("❌ FAIL  | %-35s | %s | %v\n", tc.Name, msg, duration)
		return TestResult{TestCase: tc, Passed: false, ErrorMsg: msg, Duration: duration}
	}

	// Check body contains expected string
	bodyBytes, _ := io.ReadAll(resp.Body)
	body := strings.ToLower(string(bodyBytes))

	if !strings.Contains(body, strings.ToLower(tc.ExpectContains)) {
		msg := fmt.Sprintf("Body did not contain: %s", tc.ExpectContains)
		fmt.Printf("❌ FAIL  | %-35s | %s | %v\n", tc.Name, msg, duration)
		return TestResult{TestCase: tc, Passed: false, ErrorMsg: msg, Duration: duration}
	}

	fmt.Printf("✅ PASS  | %-35s | %v\n", tc.Name, duration)
	return TestResult{TestCase: tc, Passed: true, Duration: duration}
}

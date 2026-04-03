package main

import (
	"fmt"
	"os"
	"time"
)

func generateReport(results []TestResult) {
	passed := 0
	failed := 0
	for _, r := range results {
		if r.Passed {
			passed++
		} else {
			failed++
		}
	}

	html := fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
    <title>API Test Report</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; background: #f5f5f5; }
        h1 { color: #333; }
        .summary { display: flex; gap: 20px; margin-bottom: 30px; }
        .card { padding: 20px 40px; border-radius: 8px; color: white; font-size: 24px; font-weight: bold; }
        .pass-card { background: #4CAF50; }
        .fail-card { background: #f44336; }
        table { width: 100%%; border-collapse: collapse; background: white; border-radius: 8px; overflow: hidden; box-shadow: 0 2px 8px rgba(0,0,0,0.1); }
        th { background: #333; color: white; padding: 12px 16px; text-align: left; }
        td { padding: 12px 16px; border-bottom: 1px solid #eee; }
        .pass { color: #4CAF50; font-weight: bold; }
        .fail { color: #f44336; font-weight: bold; }
        .timestamp { color: #999; font-size: 14px; margin-bottom: 20px; }
    </style>
</head>
<body>
    <h1>🧪 API Test Report</h1>
    <p class="timestamp">Generated: %s</p>
    <div class="summary">
        <div class="card pass-card">✅ %d Passed</div>
        <div class="card fail-card">❌ %d Failed</div>
    </div>
    <table>
        <tr>
            <th>Test Name</th>
            <th>Method</th>
            <th>URL</th>
            <th>Status</th>
            <th>Duration</th>
            <th>Error</th>
        </tr>
`, time.Now().Format("2006-01-02 15:04:05"), passed, failed)

	for _, r := range results {
		status := `<span class="pass">PASS</span>`
		if !r.Passed {
			status = `<span class="fail">FAIL</span>`
		}
		html += fmt.Sprintf(`
        <tr>
            <td>%s</td>
            <td>%s</td>
            <td>%s</td>
            <td>%s</td>
            <td>%v</td>
            <td>%s</td>
        </tr>`, r.TestCase.Name, r.TestCase.Method, r.TestCase.URL, status, r.Duration, r.ErrorMsg)
	}

	html += `
    </table>
</body>
</html>`

	os.WriteFile("report.html", []byte(html), 0644)
	fmt.Println("📄 Report saved to report.html")
}

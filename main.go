package main

import (
	"fmt"
	"html"
	"os"
	"path/filepath"

	"github.com/chooklii/parkrun-milestones-ui/milestones"
)

func buildReport() string {
	report, err := milestones.GenerateHofgartenReport()
	if err != nil {
		return fmt.Sprintf(`<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>Hofgarten Milestones</title></head>
<body>
  <h1>Error generating report</h1>
  <pre>%s</pre>
</body>
</html>
`, html.EscapeString(err.Error()))
	}

	return fmt.Sprintf(`<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>Hofgarten Milestones</title>
  <style>
    body { font-family: system-ui, sans-serif; margin: 2rem; }
    table { border-collapse: collapse; }
    th, td { border: 1px solid #ccc; padding: 0.4rem 0.7rem; }
  </style>
</head>
<body>
%s
</body>
</html>
`, report)
}

func main() {
	outDir := "dist"
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(outDir, "index.html"), []byte(buildReport()), 0o644); err != nil {
		panic(err)
	}
}

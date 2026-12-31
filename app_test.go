package main

import (
	"testing"

	"fyne.io/fyne/v2/test"
)

// TestSelectFilesWithoutSubmission verifies that leaving the selection window without submitting returns no report.
func TestSelectFilesWithoutSubmission(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	report, path := selectFiles(app)
	if report != "" || path != "" {
		t.Fatalf("selectFiles without submission = (%q, %q), want empty values", report, path)
	}
}

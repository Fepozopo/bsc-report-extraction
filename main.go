package main

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2/app"
	"github.com/ncruces/zenity"
)

// main initializes the application, collects a report selection, and processes the selected file.
func main() {
	startTime := time.Now()

	logger, logFile, err := CreateLogger("main", "", "", "ERROR")
	if err != nil {
		// Native dialogs remain visible when the Windows build has no console.
		_ = zenity.Error(fmt.Sprintf("Failed to create log file: %v", err), zenity.Title("Report Extractor"))
		return
	}
	defer logFile.Close()

	// A stable reverse-domain ID gives Fyne a persistent namespace for preferences.
	myApp := app.NewWithID("com.github.fepozopo.bsc-report-extraction")
	defer myApp.Quit()

	reportType, inputExcelFile := selectFiles(myApp)

	// If no file is selected, exit the program
	if inputExcelFile == "" {
		logger.Printf("No file selected")
		return
	}

	// Process the Excel file
	err = processExcelFile(reportType, inputExcelFile)
	if err != nil {
		logger.Printf("Error processing Excel file: %v", err)
		_ = zenity.Error(fmt.Sprintf("Error processing Excel file: %v", err), zenity.Title("Report Extractor"))
		return
	}

	_ = zenity.Info(fmt.Sprintf("Done!\nElapsed time: %v", time.Since(startTime)), zenity.Title("Report Extractor"))
}

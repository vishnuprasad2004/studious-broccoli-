package main

import (
    "fmt"
    "time"
	"math/rand/v2"
    "strings"
)

const (
	Reset  = "\033[0m"
	Bold   = "\033[1m"
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Cyan   = "\033[36m"
)

type LogSummary struct {
    Total  int
    Info   int
    Warn   int
    Error  int
}

func GenerateLogs(n int) []string {
    // TODO: Generate n log entries
	var logs []string = make([]string, n)
	errorTypes := []string{"INFO", "WARN", "ERROR"}
    errorMessages := []string{"User logged in", "User logged out", "File not found", "Database connection failed", "Invalid input", "Timeout occurred", "Permission denied", "Resource not available", "Operation successful", "Operation failed"}

	for i:=range n {
		var currErrorType string = errorTypes[rand.IntN(len(errorTypes))]
        var currErrorMessage string = errorMessages[rand.IntN(len(errorMessages))]
		logs[i] = fmt.Sprintf("%s %s: %s", time.Now().Format("2006-01-02 15:04:05"), currErrorType, currErrorMessage)
        // fmt.Println(logs[i])
	}
    return logs
}

func AnalyzeLogsV1(logs []string) LogSummary {
    // TODO: Parse and count log levels
    summary := LogSummary{}
    for _, log := range logs {
        if strings.Contains(log, "INFO") {
            summary.Info++
        } else if strings.Contains(log, "WARN") {
            summary.Warn++
        } else if strings.Contains(log, "ERROR") {
            summary.Error++
        }
        summary.Total++
    }
    return summary
}

func AnalyzeLogsV2(logs []string) LogSummary {
    // TODO: Parse and count log levels
    summary := LogSummary{}
    for _, log := range logs {
        if strings.Contains(strings.Split(log, " ")[2], "INFO") {
            summary.Info++
        } else if strings.Contains(strings.Split(log, " ")[2], "WARN") {
            summary.Warn++
        } else if strings.Contains(strings.Split(log, " ")[2], "ERROR") {
            summary.Error++
        }
        summary.Total++
    }
    return summary
}

func AnalyzeLogsV3(logs []string) LogSummary {
    summary := LogSummary{}

    for _, log := range logs {
        parts := strings.Split(log, " ")

        if len(parts) < 3 {
            continue
        }

        switch parts[2] {
        case "INFO:":
            summary.Info++
        case "WARN:":
            summary.Warn++
        case "ERROR:":
            summary.Error++
        }

        summary.Total++
    }
    return summary
}

func AnalyzeLogsV4(logs []string) LogSummary {
    summary := LogSummary{}

    for _, log := range logs {
        _, rest, ok := strings.Cut(log, " ")
        if !ok {
            continue
        }
        
        _, rest, ok = strings.Cut(rest, " ")
        if !ok {
            continue
        }
        level, _, _ := strings.Cut(rest, " ")
        if strings.Contains(level, "INFO") {
            summary.Info++;
        } else if strings.Contains(level, "WARN") {
            summary.Warn++;
        } else if strings.Contains(level, "ERROR") {
            summary.Error++;
        }
        summary.Total++;
    }
    return summary
}

func AnalyzeLogsV5(logs []string) LogSummary {
    summary := LogSummary{}

    for _, log := range logs {
        summary.Total++

        if len(log) < 20 {
            continue
        }

        rest := log[20:]

        if len(rest) >= 5 && rest[:5] == "INFO:" {
            summary.Info++
        } else if len(rest) >= 5 && rest[:5] == "WARN:" {
            summary.Warn++
        } else if len(rest) >= 6 && rest[:6] == "ERROR:" {
            summary.Error++
        }
    }

    return summary
}




func main() {
    logs := GenerateLogs(100000)

    start := time.Now()

    summary := AnalyzeLogsV3(logs)
    elapsed := time.Since(start)


    fmt.Println("============ LOG SUMMARY ============ ")
    fmt.Printf("%s%-13s%d%s\n", Bold, "Total Logs:", summary.Total, Reset)
    fmt.Printf("%s%-13s%d%s\n", Green,"Info:", summary.Info, Reset)
    fmt.Printf("%s%-13s%d%s\n", Yellow, "Warn:", summary.Warn, Reset)
    fmt.Printf("%s%-13s%d%s\n", Red, "Error:", summary.Error, Reset)

    fmt.Println("Processing Time:", elapsed)
}
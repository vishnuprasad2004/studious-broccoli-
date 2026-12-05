package main

import "testing"

func BenchmarkAnalyzeLogsV1(b *testing.B) {
    logs := GenerateLogs(100000)
    b.ReportAllocs()

    for b.Loop() {
        AnalyzeLogsV1(logs)
    }
}

func BenchmarkAnalyzeLogsV2(b *testing.B) {
    logs := GenerateLogs(100000)
    b.ReportAllocs()

    for b.Loop() {
        AnalyzeLogsV2(logs)
    }
}

func BenchmarkAnalyzeLogsV3(b *testing.B) {
    logs := GenerateLogs(100000)
    b.ReportAllocs()

    for b.Loop() {
        AnalyzeLogsV3(logs)
    }
}

func BenchmarkAnalyzeLogsV4(b *testing.B) {
    logs := GenerateLogs(100000)
    b.ReportAllocs()

    for b.Loop() {
        AnalyzeLogsV4(logs)
    }
}

func BenchmarkAnalyzeLogsV5(b *testing.B) {
    logs := GenerateLogs(100000)
    b.ReportAllocs()

    for b.Loop() {
        AnalyzeLogsV5(logs)
    }
}
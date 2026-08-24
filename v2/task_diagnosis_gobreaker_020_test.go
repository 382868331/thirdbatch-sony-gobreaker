package gobreaker

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisGobreaker020SourceContract(t *testing.T) {
    source, err := os.ReadFile("gobreaker.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if cb.counts.ConsecutiveSuccesses >= cb.maxRequests {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if cb.counts.ConsecutiveSuccesses > cb.maxRequests {") {
        t.Fatalf("mutated source contract is still present")
    }
}

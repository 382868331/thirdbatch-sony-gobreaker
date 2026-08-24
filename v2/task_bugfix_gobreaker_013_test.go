package gobreaker

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGobreaker013SourceContract(t *testing.T) {
    source, err := os.ReadFile("counter.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if len(rc.buckets) == 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if len(rc.buckets) != 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}

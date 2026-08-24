package gobreaker

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGobreaker011SourceContract(t *testing.T) {
    source, err := os.ReadFile("counter.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if rc.age-age < uint64(len(rc.buckets)) {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if rc.age-age <= uint64(len(rc.buckets)) {") {
        t.Fatalf("mutated source contract is still present")
    }
}

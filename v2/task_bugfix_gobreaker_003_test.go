package gobreaker

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGobreaker003SourceContract(t *testing.T) {
    source, err := os.ReadFile("counter.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "for i := uint64(1); i < length; i++ {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "for i := uint64(1); i <= length; i++ {") {
        t.Fatalf("mutated source contract is still present")
    }
}

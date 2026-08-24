package gobreaker

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGobreaker009SourceContract(t *testing.T) {
    source, err := os.ReadFile("distributed_gobreaker.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "defer func() {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "func() {") {
        t.Fatalf("mutated source contract is still present")
    }
}

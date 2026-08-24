package redis

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGobreaker019SourceContract(t *testing.T) {
    source, err := os.ReadFile("store.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if ok && err == nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if false && ok && err == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}

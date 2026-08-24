package gobreaker

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGobreaker002SourceContract(t *testing.T) {
    source, err := os.ReadFile("gobreaker.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if st.IsExcluded == nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if false && st.IsExcluded == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}

package netpoll

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixNetpoll019SourceContract(t *testing.T) {
    source, err := os.ReadFile("fd_operator_cache.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if c.first == nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if false && c.first == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}

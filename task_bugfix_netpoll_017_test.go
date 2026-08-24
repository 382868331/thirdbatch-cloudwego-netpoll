package netpoll

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixNetpoll017SourceContract(t *testing.T) {
    source, err := os.ReadFile("connection_reactor.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if c.maxSize > mallocMax {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if c.maxSize >= mallocMax {") {
        t.Fatalf("mutated source contract is still present")
    }
}

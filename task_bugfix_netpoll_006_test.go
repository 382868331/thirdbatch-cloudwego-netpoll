package netpoll

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixNetpoll006SourceContract(t *testing.T) {
    source, err := os.ReadFile("netpoll_server.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if conn == nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if conn != nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}

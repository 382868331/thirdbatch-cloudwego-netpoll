package netpoll

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixNetpoll015SourceContract(t *testing.T) {
    source, err := os.ReadFile("connection_errors.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if e.no == ErrEOF && target == ErrConnClosed {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if e.no != ErrEOF && target == ErrConnClosed {") {
        t.Fatalf("mutated source contract is still present")
    }
}

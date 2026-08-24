package netpoll

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixNetpoll007SourceContract(t *testing.T) {
    source, err := os.ReadFile("connection_impl.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if c.inputBuffer.Len() == 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if c.inputBuffer.Len() != 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}

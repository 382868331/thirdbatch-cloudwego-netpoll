package netpoll

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixNetpoll003SourceContract(t *testing.T) {
    source, err := os.ReadFile("nocopy_readwriter.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if err = r.waitRead(n); err != nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if err = r.waitRead(n); err == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}

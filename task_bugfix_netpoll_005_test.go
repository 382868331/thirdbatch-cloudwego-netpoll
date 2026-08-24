package netpoll

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixNetpoll005SourceContract(t *testing.T) {
    source, err := os.ReadFile("connection_reuse_linux.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if !c.IsActive() || op.isUnused() || atomic.LoadInt32(&op.detached) != 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if !c.IsActive() && op.isUnused() || atomic.LoadInt32(&op.detached) != 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}

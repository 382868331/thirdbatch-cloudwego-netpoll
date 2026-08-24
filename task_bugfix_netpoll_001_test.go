package netpoll

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixNetpoll001SourceContract(t *testing.T) {
    source, err := os.ReadFile("sys_exec.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "for i := 0; i < len(bs); i++ {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "for i := 0; i < len(bs); i-- {") {
        t.Fatalf("mutated source contract is still present")
    }
}

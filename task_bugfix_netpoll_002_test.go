package netpoll

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixNetpoll002SourceContract(t *testing.T) {
    source, err := os.ReadFile("nocopy_linkbuffer.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "for ack := l; ack > 0; {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "for ack := l; ack >= 0; {") {
        t.Fatalf("mutated source contract is still present")
    }
}

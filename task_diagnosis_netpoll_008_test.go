package netpoll

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisNetpoll008SourceContract(t *testing.T) {
    source, err := os.ReadFile("nocopy_linkbuffer.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "for node := b.head; node != nil; node = node.next {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "for node := b.head; node == nil; node = node.next {") {
        t.Fatalf("mutated source contract is still present")
    }
}

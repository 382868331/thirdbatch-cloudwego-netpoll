package netpoll

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixNetpoll011SourceContract(t *testing.T) {
    source, err := os.ReadFile("nocopy_linkbuffer_race.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "defer b.Unlock()") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "b.Unlock()") {
        t.Fatalf("mutated source contract is still present")
    }
}

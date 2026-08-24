package netpoll

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisNetpoll012SourceContract(t *testing.T) {
    source, err := os.ReadFile("nocopy_readwriter.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return 0, err") {
        t.Fatalf("expected source contract is missing")
    }
}

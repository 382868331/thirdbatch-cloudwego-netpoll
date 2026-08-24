package netpoll

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisNetpoll004SourceContract(t *testing.T) {
    source, err := os.ReadFile("connection_impl.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return 0, Exception(ErrConcurrentAccess, \"when write\")") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return 1, Exception(ErrConcurrentAccess, \"when write\")") {
        t.Fatalf("mutated source contract is still present")
    }
}

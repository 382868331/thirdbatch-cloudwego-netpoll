package netpoll

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisNetpoll016SourceContract(t *testing.T) {
    source, err := os.ReadFile("net_netfd_conn.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if err == syscall.EAGAIN {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if err != syscall.EAGAIN {") {
        t.Fatalf("mutated source contract is still present")
    }
}

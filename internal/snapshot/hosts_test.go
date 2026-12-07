package snapshot

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExportRealSpecimenGeneratesHostsAndServices(t *testing.T) {
	specimen := filepath.Join("..", "..", "testdata", "specimens", "Caso1_Grupo09-2.pkt")
	if _, err := os.Stat(specimen); os.IsNotExist(err) {
		t.Skip("specimen not present")
	}

	outDir := filepath.Join(t.TempDir(), "snap")
	res, err := Export(specimen, outDir)
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	if res.HostCount == 0 {
		t.Fatalf("HostCount = 0, want > 0 for real specimen")
	}
	if res.ServiceCount == 0 {
		t.Fatalf("ServiceCount = 0, want > 0 for real specimen")
	}
	if res.WirelessCount == 0 {
		t.Fatalf("WirelessCount = 0, want > 0 for real specimen")
	}

	if _, err := os.Stat(filepath.Join(outDir, "hosts", "PC_VENTAS1.json")); err != nil {
		t.Fatalf("missing host JSON for PC_VENTAS1: %v", err)
	}
	if _, err := os.Stat(filepath.Join(outDir, "services", "DNS_ISP.json")); err != nil {
		t.Fatalf("missing service JSON for DNS ISP: %v", err)
	}
	if _, err := os.Stat(filepath.Join(outDir, "wireless", "AP1_LIMA.json")); err != nil {
		t.Fatalf("missing wireless JSON for AP1_LIMA: %v", err)
	}
}

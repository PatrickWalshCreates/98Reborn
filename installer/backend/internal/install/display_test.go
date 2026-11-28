package install

import (
	"fmt"
	"github.com/win9x-modern/w9xm/internal/engine"
	"github.com/win9x-modern/w9xm/internal/module"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInsertAfter(t *testing.T) {
	in := []byte("[Mfg.VM]\r\n%VESAPCI.DeviceDesc%=VESA, PCI\\CC_0300\r\n\r\n[VESA]\r\n")
	out, ok := insertAfter(in, `=VESA, PCI\CC_0300`, []string{`%VESAPCI.DeviceDesc%=VESA, PCI\VEN_8086&DEV_0166`})
	if !ok {
		t.Fatal("marker not found")
	}
	want := "PCI\\CC_0300\r\n%VESAPCI.DeviceDesc%=VESA, PCI\\VEN_8086&DEV_0166\r\n\r\n[VESA]"
	if !strings.Contains(string(out), want) {
		t.Fatalf("got %q", out)
	}
}

func TestExactIDLines(t *testing.T) {
	for _, e := range exactIDs {
		l := fmt.Sprintf(e.line, "VEN_8086&DEV_A0ED")
		if !strings.HasSuffix(l, `PCI\VEN_8086&DEV_A0ED`) || strings.Contains(l, "%%") || !strings.Contains(e.marker, `PCI\CC_`) {
			t.Errorf("%s: line %q marker %q", e.inf, l, e.marker)
		}
	}
}

func TestSmartSoundGetsWDMHDA(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "WINDOWS", "INF"), 0o755)
	inf := "[SiriusCybernetics]\r\n%*WDM_HDA.DeviceDesc%=WDM_HDA,            , PCI\\CC_0403\r\n"
	os.WriteFile(filepath.Join(dir, "WINDOWS", "INF", "WDMHDA.INF"), []byte(inf), 0o644)
	f := &module.Facts{PCI: []module.PCIDevice{
		{ID: "8086:a0c8", Class: "040100"}, // Tiger Lake Smart Sound
		{ID: "8086:266e", Class: "040100"}, // ICH6 AC'97: not HD Audio
		{ID: "10de:0ba0", Class: "040300"}, // plain HD Audio
	}}
	if err := AddExactIDs(engine.DirTarget(dir), f); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(filepath.Join(dir, "WINDOWS", "INF", "WDMHDA.INF"))
	for _, want := range []string{`PCI\VEN_8086&DEV_A0C8`, `PCI\VEN_10DE&DEV_0BA0`} {
		if !strings.Contains(string(got), want) {
			t.Errorf("missing %s:\n%s", want, got)
		}
	}
	if strings.Contains(string(got), "DEV_266E") {
		t.Errorf("AC'97 controller added:\n%s", got)
	}
}

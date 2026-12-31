package platform

import (
	"encoding/binary"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestStartupTaskXML(t *testing.T) {
	raw := startupTaskXML(`PC\a&b`, `C:\x <y>\vigil-app.exe`)[2:]
	units := make([]uint16, len(raw)/2)
	for i := range units {
		units[i] = binary.LittleEndian.Uint16(raw[2*i:])
	}
	doc := string(utf16.Decode(units))
	for _, want := range []string{`<UserId>PC\a&amp;b</UserId>`, `<Command>C:\x &lt;y&gt;\vigil-app.exe</Command>`} {
		if !strings.Contains(doc, want) {
			t.Errorf("missing %s", want)
		}
	}
	if taskDisabled(doc) {
		t.Error("a new task reads as disabled")
	}
	if !taskDisabled("<Settings><Enabled>false</Enabled></Settings>") {
		t.Error("a disabled task reads as enabled")
	}
}

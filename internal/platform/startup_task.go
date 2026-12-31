package platform

import (
	"encoding/binary"
	"encoding/xml"
	"strings"
	"unicode/utf16"
)

// Windows starts the programs under its Run key one at a time, which can take
// minutes after login. A logon task does not wait in that queue.

func escapeXML(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s)) // a Builder cannot fail
	return b.String()
}

// startupTaskXML describes a task that runs program in the tray when user logs
// in. The settings undo defaults that would hold it back on battery, stop it
// after three days or run it at low priority.
func startupTaskXML(user, program string) []byte {
	user, program = escapeXML(user), escapeXML(program)
	doc := `<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <RegistrationInfo><Description>Starts Vigil when you sign in.</Description></RegistrationInfo>
  <Triggers><LogonTrigger><UserId>` + user + `</UserId></LogonTrigger></Triggers>
  <Principals><Principal id="Author"><UserId>` + user + `</UserId><LogonType>InteractiveToken</LogonType><RunLevel>LeastPrivilege</RunLevel></Principal></Principals>
  <Settings>
    <MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>
    <DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>
    <StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>
    <ExecutionTimeLimit>PT0S</ExecutionTimeLimit>
    <Priority>5</Priority>
  </Settings>
  <Actions Context="Author"><Exec><Command>` + program + `</Command><Arguments>--hidden</Arguments></Exec></Actions>
</Task>
`
	// Task Scheduler reads UTF-16 with a byte order mark.
	out := []byte{0xff, 0xfe}
	for _, u := range utf16.Encode([]rune(doc)) {
		out = binary.LittleEndian.AppendUint16(out, u)
	}
	return out
}

// taskDisabled reports whether a task's XML says it was switched off.
func taskDisabled(doc string) bool {
	_, settings, _ := strings.Cut(doc, "<Settings>")
	settings, _, _ = strings.Cut(settings, "</Settings>")
	return strings.Contains(settings, "<Enabled>false</Enabled>")
}

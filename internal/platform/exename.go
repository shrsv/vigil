package platform

import "strings"

// Discord's game detection lists a game called "Vigil" as "vigil/vigil.exe",
// so an install at ...\Vigil\vigil.exe gets the game overlay drawn on top of
// it. Vigil's exe is therefore named WindowsExe.
const (
	legacyExe  = "vigil.exe"
	WindowsExe = "vigil-app.exe"
)

// hasLegacyName reports whether path is one Discord mistakes for the game.
func hasLegacyName(path string) bool {
	path = strings.ToLower(strings.ReplaceAll(path, `\`, "/"))
	return strings.HasSuffix(path, "/vigil/"+legacyExe)
}

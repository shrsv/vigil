package platform

import "testing"

func TestHasLegacyName(t *testing.T) {
	for path, want := range map[string]bool{
		`C:\Users\a\AppData\Local\Programs\Vigil\vigil.exe`:     true,
		`C:\Users\a\AppData\Local\Programs\Vigil\vigil-app.exe`: false,
		`D:\dev\vigil\bin\vigil.exe`:                            false,
		`C:\Downloads\vigil.exe`:                                false,
	} {
		if got := hasLegacyName(path); got != want {
			t.Errorf("hasLegacyName(%q) = %v, want %v", path, got, want)
		}
	}
}

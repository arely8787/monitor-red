package auth

import "testing"

func TestPhoneNormalizes(t *testing.T) {
	for input, want := range map[string]string{
		"7711234567":       "+527711234567",
		" 771 123 4567 ":   "+527711234567",
		"(771) 123-45-67":  "+527711234567",
		"771.123.4567":     "+527711234567",
		"+527711234567":    "+527711234567",
		"+52 771 123 4567": "+527711234567",
		"+5217711234567":   "+527711234567", // formato anterior de celulares
		"+14155550123":     "+14155550123",
		"+34 612 34 56 78": "+34612345678",
		"+447911123456":    "+447911123456",
		"+123456789012345": "+123456789012345", // 15 dígitos, el máximo de E.164
	} {
		got, err := Phone(input)
		if err != nil || got != want {
			t.Errorf("Phone(%q) = %q, %v; se esperaba %q", input, got, err, want)
		}
	}
}

func TestPhoneRejects(t *testing.T) {
	for _, input := range []string{
		"",                  // vacío
		"   ",               // solo espacios
		"771123456",         // 9 dígitos
		"77112345678",       // 11 dígitos sin +
		"527711234567",      // código de país sin +
		"0771234567",        // empieza en 0
		"77112345ab",        // letras
		"+52771abc4567",     // letras con +
		"+",                 // solo el signo
		"++527711234567",    // doble +
		"52+7711234567",     // + en medio
		"+52771123456",      // México con 9 dígitos
		"+5277112345678",    // México con 11 dígitos que no empiezan en 1
		"+1234567",          // 7 dígitos
		"+1234567890123456", // 16 dígitos
		"+0123456789",       // código de país 0
		"７７１１２３４５６７",        // dígitos de ancho completo
	} {
		if got, err := Phone(input); err == nil {
			t.Errorf("Phone(%q) aceptó %q", input, got)
		} else if err.Error() == "" {
			t.Errorf("Phone(%q): error sin mensaje", input)
		}
	}
}

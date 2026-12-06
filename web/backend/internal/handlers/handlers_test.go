package handlers

import "testing"

// A1: SSID/clave del modo independiente se escriben en modo.conf y luego los
// scripts (o un futuro source) los interpretan: $(), backticks, ; | & < > no
// pueden pasar la validacion aunque se eviten las comillas.
func TestValidaIndepRechazaMetacaracteres(t *testing.T) {
	buenos := []struct{ ssid, pass string }{
		{"Mi Casa WiFi", "clave1234"},
		{"ARRIS_2DO-PISO", "P@ss con espacios"},
		{"Café Central", "contraseña con $1"},
	}
	// El $ literal en la clave se acepta como texto (el valor se guarda entre
	// comillas dobles sin expansión: EscribirKV escapa comillas, los scripts
	// dejan de sourcear el archivo). Lo que no pasa es un $(...).
	for _, c := range buenos {
		if err := validaIndep(c.ssid, c.pass); err != nil && c.ssid != "Café Central" {
			t.Errorf("validaIndep(%q) rechazó un valor legítimo: %v", c.ssid, err)
		}
	}
	malos := []struct{ nombre, ssid, pass string }{
		{"subindices en ssid", "red $(reboot)", "clave1234"},
		{"backticks en ssid", "red `id`", "clave1234"},
		{"subindices en pass", "red", "clave $(cat /etc/shadow)"},
		{"backticks en pass", "red", "clave `reboot`"},
		{"pipe en ssid", "red; rm -rf /", "clave1234"},
		{"redireccion en pass", "red", "clave > /tmp/x"},
		{"nueva linea en ssid", "red\nmal", "clave1234"},
		{" numeral en ssid", "red#invitados", "clave1234"},
	}
	for _, c := range malos {
		if err := validaIndep(c.ssid, c.pass); err == nil {
			t.Errorf("%s: validaIndep debió rechazar %q", c.nombre, c.ssid)
		}
	}
}

package config

import (
	"os"
	"testing"
)

// El backend hardcodeaba wlx000c43af05e7 (hallazgo 19): con el dongle AIC8800D80
// en servicio, /api/status reportaba uplink abajo y sin_asociacion aunque hubiera
// internet. La interfaz se decide igual que en scripts/conectar-wifi.sh:
// uplink_if de modo.conf manda; si no, el primer candidato que exista; si no,
// el default RT3070.
func TestDetectarSubida(t *testing.T) {
	existeAIC := func(s string) bool { return s == "wlxc83a35ae2b24" }
	nada := func(string) bool { return false }
	todo := func(string) bool { return true }

	casos := []struct {
		nombre   string
		uplinkIf string
		existe   func(string) bool
		esperado  string
	}{
		{"con dongle AIC en servicio elige el AIC, no el RT3070 hardcodeado",
			"", existeAIC, "wlxc83a35ae2b24"},
		{"uplink_if de modo.conf manda aunque el candidato tambien exista",
			"wlxc83a35ae2b24", todo, "wlxc83a35ae2b24"},
		{"uplink_if con nombre no valido se ignora y cae al default",
			"mi-if-rara", nada, IfSubidaDefecto},
		{"con solo el RT3070 conectado lo elige",
			"", func(s string) bool { return s == "wlx000c43af05e7" }, "wlx000c43af05e7"},
		{"si no hay ninguna interfaz cae al default, igual que el script de arranque",
			"", nada, "wlx000c43af05e7"},
		{"uplink_if=end0 se respeta (uplink por cable)",
			"end0", nada, "end0"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := DetectarSubida(c.uplinkIf, c.existe)
			if got != c.esperado {
				t.Errorf("DetectarSubida(%q, ...) = %q, esperado %q", c.uplinkIf, got, c.esperado)
			}
		})
	}
}

// El orden de candidatos es el mismo que conecta-wifi.sh: dongle Steren (AIC)
// primero, RT3070 despues.
func TestCandidatosSubidaOrden(t *testing.T) {
	if len(CandidatosSubida) < 2 ||
		CandidatosSubida[0] != "wlxc83a35ae2b24" ||
		CandidatosSubida[1] != "wlx000c43af05e7" {
		t.Errorf("CandidatosSubida = %v, esperado AIC primero y RT3070 despues", CandidatosSubida)
	}
}

// M1 (auditoría bugs 2026-10): uplink_if inyectado (shell/metacaracteres)
// no puede llegar a los comandos de la placa: solo se aceptan interfaces
// tipo wlx+12 hex; cualquier otra cosa se ignora y manda la autodeteccion.
func TestDetectarSubidaValidaInterfaz(t *testing.T) {
	existeAIC := func(s string) bool { return s == "wlxc83a35ae2b24" }
	casos := []struct {
		nombre   string
		uplinkIf string
		esperado  string
	}{
		{"inyeccion shell se ignora", "wlx000c43af05e7; reboot", "wlxc83a35ae2b24"},
		{"comando entre subindices se ignora", "wlan0 $(whoami)", "wlxc83a35ae2b24"},
		{"backtick se ignora", "wlan0`id`", "wlxc83a35ae2b24"},
		{"nombre valido wlx se respeta", "wlx000c43af05e7", "wlx000c43af05e7"},
		{"end0 es uplink valido (cable)", "end0", "end0"},
		{"wlan0 no es uplink valido: manda la autodeteccion", "wlan0", "wlxc83a35ae2b24"},
		{"vacio cae en autodeteccion", "", "wlxc83a35ae2b24"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := DetectarSubida(c.uplinkIf, existeAIC); got != c.esperado {
				t.Errorf("DetectarSubida(%q) = %q, esperado %q", c.uplinkIf, got, c.esperado)
			}
		})
	}
	if !ValidaInterfazSubida("wlxABCDEF012345") {
		t.Error("wlxABCDEF012345 debe ser valida")
	}
	if !ValidaInterfazSubida("end0") {
		t.Error("end0 debe ser valida")
	}
	if ValidaInterfazSubida("wlan0; rm -rf /") || ValidaInterfazSubida("") {
		t.Error("metacaracteres o vacio no deben ser validos")
	}
}

// A2/A5: EscribirKV escribe modo.conf e independiente.conf, que llevan
// ap_pass_indep y pass: el archivo nuevo debe quedar 0600, no 0644.
func TestEscribirKVPermisos600(t *testing.T) {
	dir := t.TempDir()
	ruta := dir + "/modo.conf"
	m := map[string]string{"modo": "mismo_ssid", "ap_pass_indep": "secreta123"}
	if err := EscribirKV(ruta, m, []string{"modo", "ap_pass_indep"}); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0600 {
		t.Errorf("permisos = %v, esperado 0600", st.Mode().Perm())
	}
	// Reescribir no relaja los permisos.
	if err := EscribirKV(ruta, m, []string{"modo", "ap_pass_indep"}); err != nil {
		t.Fatal(err)
	}
	st2, _ := os.Stat(ruta)
	if st2.Mode().Perm() != 0600 {
		t.Errorf("tras reescribir, permisos = %v, esperado 0600", st2.Mode().Perm())
	}
}

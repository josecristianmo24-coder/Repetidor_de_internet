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
		modo     map[string]string
		existe   func(string) bool
		esperado string
	}{
		{"uplink_tipo=ethernet manda end0",
			map[string]string{"uplink_tipo": "ethernet"}, nada, "end0"},
		{"usb con uplink_usb_if fijo lo usa",
			map[string]string{"uplink_tipo": "usb", "uplink_usb_if": "wlxc83a35ae2b24"}, existeAIC, "wlxc83a35ae2b24"},
		{"usb auto elige el primer candidato presente",
			map[string]string{"uplink_tipo": "usb", "uplink_usb_if": "auto"}, existeAIC, "wlxc83a35ae2b24"},
		{"usb_if inexistente cae a autodeteccion",
			map[string]string{"uplink_tipo": "usb", "uplink_usb_if": "wlx111111111111"}, existeAIC, "wlxc83a35ae2b24"},
		{"uplink_if legacy wlx sigue mandando en usb",
			map[string]string{"uplink_if": "wlx000c43af05e7"}, todo, "wlx000c43af05e7"},
		{"uplink_if=end0 se ignora si uplink_tipo=usb",
			map[string]string{"uplink_tipo": "usb", "uplink_if": "end0"}, existeAIC, "wlxc83a35ae2b24"},
		{"con solo el RT3070 conectado lo elige",
			map[string]string{"uplink_tipo": "usb"}, func(s string) bool { return s == "wlx000c43af05e7" }, "wlx000c43af05e7"},
		{"si no hay ninguna interfaz cae al default, igual que el script de arranque",
			map[string]string{"uplink_tipo": "usb"}, nada, IfSubidaDefecto},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := DetectarSubida(c.modo, c.existe)
			if got != c.esperado {
				t.Errorf("DetectarSubida(%v, ...) = %q, esperado %q", c.modo, got, c.esperado)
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
		modo     map[string]string
		esperado string
	}{
		{"inyeccion shell en uplink_if se ignora", map[string]string{"uplink_if": "wlx000c43af05e7; reboot"}, "wlxc83a35ae2b24"},
		{"comando entre subindices se ignora", map[string]string{"uplink_if": "wlan0 $(whoami)"}, "wlxc83a35ae2b24"},
		{"backtick se ignora", map[string]string{"uplink_if": "wlan0`id`"}, "wlxc83a35ae2b24"},
		{"inyeccion en uplink_usb_if se ignora", map[string]string{"uplink_usb_if": "wlxc83a35ae2b24; rm -rf /"}, "wlxc83a35ae2b24"},
		{"wlan0 no es uplink valido: manda la autodeteccion", map[string]string{"uplink_if": "wlan0"}, "wlxc83a35ae2b24"},
		{"vacio cae en autodeteccion", map[string]string{}, "wlxc83a35ae2b24"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := DetectarSubida(c.modo, existeAIC); got != c.esperado {
				t.Errorf("DetectarSubida(%v) = %q, esperado %q", c.modo, got, c.esperado)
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

// Uplink y salida AP: claves nuevas de modo.conf. Deben estar en DefaultModo y
// en OrdenModo (si no, EscribirModo las borra en el siguiente guardado).
func TestModoUplinkSalida(t *testing.T) {
	m := DefaultModo()
	if m["uplink_tipo"] != "usb" || m["uplink_usb_if"] != "auto" || m["salida_ap"] != "wifi" {
		t.Fatalf("defaults = %q/%q/%q, esperado usb/auto/wifi",
			m["uplink_tipo"], m["uplink_usb_if"], m["salida_ap"])
	}
	for _, k := range []string{"uplink_tipo", "uplink_usb_if", "salida_ap"} {
		hay := false
		for _, o := range OrdenModo {
			if o == k {
				hay = true
				break
			}
		}
		if !hay {
			t.Errorf("%q falta en OrdenModo: EscribirModo la perderia", k)
		}
	}
}

func TestSoloDosModosUplinkSalida(t *testing.T) {
	casos := []struct {
		nombre            string
		in                map[string]string
		tipo, usb, salida string
	}{
		{"defaults", map[string]string{}, "usb", "auto", "wifi"},
		{"ethernet fuerza salida wifi", map[string]string{"uplink_tipo": "ethernet", "salida_ap": "eth"}, "ethernet", "auto", "wifi"},
		{"usb conserva dongle y salida dual", map[string]string{"uplink_usb_if": "wlxc83a35ae2b24", "salida_ap": "wifi_eth"}, "usb", "wlxc83a35ae2b24", "wifi_eth"},
		{"tipo invalido cae a usb", map[string]string{"uplink_tipo": "satelite"}, "usb", "auto", "wifi"},
		{"usb_if invalido cae a auto", map[string]string{"uplink_usb_if": "end0"}, "usb", "auto", "wifi"},
		{"salida invalida cae a wifi", map[string]string{"salida_ap": "br0"}, "usb", "auto", "wifi"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			SoloDosModos(c.in)
			if c.in["uplink_tipo"] != c.tipo || c.in["uplink_usb_if"] != c.usb || c.in["salida_ap"] != c.salida {
				t.Errorf("quedo %q/%q/%q, esperado %q/%q/%q",
					c.in["uplink_tipo"], c.in["uplink_usb_if"], c.in["salida_ap"], c.tipo, c.usb, c.salida)
			}
		})
	}
}

// Canales medidos en wlan0 (Unisoc) con iw list el 2026-12-09: 5 GHz solo los
// habilitados sin radar detection; 2.4 GHz los tres que no se solapan.
func TestCanalesPorBanda(t *testing.T) {
	esperado := map[string][]string{
		"5g":  {"36", "40", "44", "48", "149", "153", "157", "161", "165"},
		"24g": {"1", "6", "11"},
	}
	for banda, lista := range esperado {
		got := CanalesPorBanda[banda]
		if len(got) != len(lista) {
			t.Fatalf("CanalesPorBanda[%q] = %v, esperado %v", banda, got, lista)
		}
		for i := range lista {
			if got[i] != lista[i] {
				t.Errorf("CanalesPorBanda[%q][%d] = %q, esperado %q", banda, i, got[i], lista[i])
			}
		}
	}
}

func TestCanalValido(t *testing.T) {
	casos := []struct {
		banda, canal string
		ok           bool
	}{
		{"5g", "36", true},
		{"5g", "149", true},
		{"5g", "52", false},  // DFS
		{"5g", "100", false}, // DFS
		{"5g", "34", false},  // deshabilitado
		{"5g", "11", false},  // es de 2.4 GHz
		{"24g", "6", true},
		{"24g", "11", true},
		{"24g", "36", false},
		{"24g", "12", false}, // deshabilitado en wlan0
		{"5g", "abc", false},
		{"5g", "", false},
	}
	for _, c := range casos {
		if got := CanalValido(c.banda, c.canal); got != c.ok {
			t.Errorf("CanalValido(%q, %q) = %v, esperado %v", c.banda, c.canal, got, c.ok)
		}
	}
	if CanalDefecto("5g") != "36" || CanalDefecto("24g") != "11" {
		t.Errorf("CanalDefecto = %q/%q, esperado 36/11", CanalDefecto("5g"), CanalDefecto("24g"))
	}
}

// Un canal invalido para la banda no puede quedar guardado: se cae al default
// de esa banda, y uno valido se conserva.
func TestSoloDosModosCanal(t *testing.T) {
	casos := []struct {
		nombre  string
		entrada map[string]string
		espera  string
	}{
		{"canal valido se conserva", map[string]string{"banda": "5g", "canal": "149"}, "149"},
		{"canal de otra banda se corrige", map[string]string{"banda": "24g", "canal": "36"}, "11"},
		{"canal DFS se corrige", map[string]string{"banda": "5g", "canal": "52"}, "36"},
		{"canal no numerico se corrige", map[string]string{"banda": "5g", "canal": "norte"}, "36"},
		{"canal vacio se corrige", map[string]string{"banda": "24g", "canal": ""}, "11"},
		{"sin canal se agrega el default", map[string]string{"banda": "5g"}, "36"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			SoloDosModos(c.entrada)
			if got := c.entrada["canal"]; got != c.espera {
				t.Errorf("canal = %q, esperado %q", got, c.espera)
			}
		})
	}
}

// OrdenModo debe incluir canal: EscribirKV solo escribe las claves de la lista.
func TestEscribirKVConservaCanal(t *testing.T) {
	ruta := t.TempDir() + "/modo.conf"
	m := map[string]string{"modo": "mismo_ssid", "banda": "5g", "canal": "44"}
	if err := EscribirKV(ruta, m, OrdenModo); err != nil {
		t.Fatal(err)
	}
	if got := LeerKV(ruta)["canal"]; got != "44" {
		t.Errorf("canal releido = %q, esperado 44 (¿falta en OrdenModo?)", got)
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

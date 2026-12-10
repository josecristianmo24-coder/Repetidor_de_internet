package config

import (
	"os"
	"regexp"
	"strings"
	"time"
)

const (
	BaseDir    = "/opt/orangepi-repeter"
	ConfDir    = BaseDir + "/configs"
	ModoFile   = ConfDir + "/modo.conf"
	IndFile    = ConfDir + "/independiente.conf"
	RedesFile  = ConfDir + "/redes.conf"
	AuthFile   = ConfDir + "/webauth.conf"
	LogRepetor = "/var/log/repetidor.log"
	Servicio   = "orangepi-repeter"
	IfAP       = "wlan0"
	IfEthernet = "end0"
	IfRespaldo = "wlxccbabd6ea9e9"
	// IfSubidaDefecto es el fallback del arranque (scripts/conectar-wifi.sh):
	// solo se usa cuando no hay ninguna interfaz candidata presente.
	IfSubidaDefecto = "wlx000c43af05e7"
)

// CandidatosSubida replica el orden de scripts/conectar-wifi.sh: dongle
// Steren (AIC8800D80) primero, RT3070 despues.
var CandidatosSubida = []string{"wlxc83a35ae2b24", "wlx000c43af05e7"}

// ValidaInterfazSubida reporta si el nombre es un dongle USB tipo wlx+12
// digitos hex o el puerto cableado end0 (formatos que pueden ser uplink).
// Bloquea valores con metacaracteres de shell (M1): uplink_if llega de
// modo.conf y se usa en comandos de la placa.
func ValidaInterfazSubida(nombre string) bool {
	return rxWlx.MatchString(nombre) || nombre == "end0"
}

var rxWlx = regexp.MustCompile(`^wlx[0-9a-fA-F]{12}$`)

// ValidaUSBIf acepta "auto" o un nombre de dongle wlx+12 digitos hex.
func ValidaUSBIf(nombre string) bool {
	return nombre == "auto" || rxWlx.MatchString(nombre)
}

// ValidaSalidaAP acepta los tres roles del puerto Ethernet.
func ValidaSalidaAP(v string) bool {
	return v == "wifi" || v == "wifi_eth" || v == "eth"
}

// DetectarSubida decide la interfaz de subida con las mismas reglas que el
// script de arranque: uplink_tipo manda (ethernet -> end0); en usb,
// uplink_usb_if si existe; si no, uplink_if legacy valido; si no, el primer
// candidato presente; si no hay ninguno, IfSubidaDefecto.
func DetectarSubida(m map[string]string, existe func(string) bool) string {
	if m["uplink_tipo"] == "ethernet" {
		return IfEthernet
	}
	if usb := m["uplink_usb_if"]; usb != "" && usb != "auto" && rxWlx.MatchString(usb) && existe(usb) {
		return usb
	}
	// uplink_if es la clave vieja: se respeta solo para dongles wlx.
	if up := m["uplink_if"]; rxWlx.MatchString(up) && existe(up) {
		return up
	}
	for _, c := range CandidatosSubida {
		if existe(c) {
			return c
		}
	}
	return IfSubidaDefecto
}

// ExisteInterfaz reporta si la interfaz esta dada de alta en el kernel.
func ExisteInterfaz(nombre string) bool {
	if nombre == "" {
		return false
	}
	_, err := os.Stat("/sys/class/net/" + nombre)
	return err == nil
}

// IfSubida devuelve la interfaz de subida vigente en cada llamada (la
// autodeteccion no se congela al arrancar el proceso: el dongle USB puede
// enumerar despues de que el backend arranque).
func IfSubida() string {
	return DetectarSubida(LeerModo(), ExisteInterfaz)
}

const (
	CookieName = "repeter_sesion"
	SesionTTL  = 12 * 24 * time.Hour // 12 horas
	MaxSalida  = 24000
)

// CanalesPorBanda es la lista blanca de canales del AP. En 5 GHz son los que
// wlan0 (driver Unisoc) reporta habilitados y sin radar detection en iw list
// (medido el 2026-12-09); en 2.4 GHz, los tres que no se solapan. Los canales
// DFS quedan fuera: hostapd falla con ellos en este driver (docs/05, hallazgo 20).
var CanalesPorBanda = map[string][]string{
	"5g":  {"36", "40", "44", "48", "149", "153", "157", "161", "165"},
	"24g": {"1", "6", "11"},
}

// CanalValido reporta si el canal pertenece a la lista blanca de la banda.
func CanalValido(banda, canal string) bool {
	for _, c := range CanalesPorBanda[banda] {
		if c == canal {
			return true
		}
	}
	return false
}

// CanalDefecto es el canal seguro de cada banda si no hay uno valido guardado.
func CanalDefecto(banda string) string {
	if banda == "24g" {
		return "11"
	}
	return "36"
}

// ModoConfig contiene las claves de configuración de modo
type ModoConfig struct {
	Modo        string `json:"modo"`
	Banda       string `json:"banda"`
	Canal       string `json:"canal"`
	APSSIDIndep string `json:"ap_ssid_indep"`
	APPassIndep string `json:"ap_pass_indep"`
	APSubnet    string `json:"ap_subnet"`
	APRangoIni  string `json:"ap_rango_ini"`
	APRangoFin  string `json:"ap_rango_fin"`
	APIP        string `json:"ap_ip"`
	APLease     string `json:"ap_lease"`
}

// DefaultModo retorna la configuración por defecto
func DefaultModo() map[string]string {
	return map[string]string{
		"modo":          "mismo_ssid",
		"banda":         "5g",
		"canal":         "36",
		"uplink_tipo":   "usb",
		"uplink_usb_if": "auto",
		"salida_ap":     "wifi",
		"ap_ssid_indep": "Repeater",
		"ap_pass_indep": "",
		"ap_subnet":     "10.42.0",
		"ap_rango_ini":  "10",
		"ap_rango_fin":  "254",
		"ap_ip":         "10.42.0.1",
		"ap_lease":      "12h",
	}
}

// OrdenModo define el orden de escritura en el archivo
var OrdenModo = []string{
	"modo", "banda", "canal", "uplink_tipo", "uplink_usb_if", "salida_ap",
	"ap_ssid_indep", "ap_pass_indep", "ap_subnet",
	"ap_rango_ini", "ap_rango_fin", "ap_ip", "ap_lease",
}

// LeerKV lee un archivo key=value simple
func LeerKV(ruta string) map[string]string {
	m := map[string]string{}
	b, err := os.ReadFile(ruta)
	if err != nil {
		return m
	}
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		if i := strings.Index(l, "="); i > 0 {
			k := strings.TrimSpace(l[:i])
			v := strings.TrimSpace(l[i+1:])
			if len(v) >= 2 && v[0] == '"' && v[len(v)-1] == '"' {
				v = v[1 : len(v)-1]
			}
			m[k] = v
		}
	}
	return m
}

// EscribirKV escribe un mapa key=value de forma atómica
func EscribirKV(ruta string, m map[string]string, orden []string) error {
	var sb strings.Builder
	sb.WriteString("# Generado por la web. Editar a mano se pierde en el próximo guardado.\n")
	for _, k := range orden {
		if v, ok := m[k]; ok {
			if strings.Contains(v, "\"") {
				sb.WriteString(k + "=" + v + "\n")
			} else {
				sb.WriteString(k + "=\"" + v + "\"\n")
			}
		}
	}
	tmp := ruta + ".tmp"
	// 0600: estos archivos guardan ap_pass_indep / pass de redes (A2): ni el
	// grupo ni otros pueden leer secretos de configuracion.
	if err := os.WriteFile(tmp, []byte(sb.String()), 0600); err != nil {
		return err
	}
	if err := os.Chmod(tmp, 0600); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, ruta)
}

// LeerModo lee la configuración de modo con valores por defecto
func LeerModo() map[string]string {
	m := DefaultModo()
	for k, v := range LeerKV(ModoFile) {
		m[k] = v
	}
	return m
}

// EscribirModo escribe la configuración de modo
func EscribirModo(m map[string]string) error {
	SoloDosModos(m)
	return EscribirKV(ModoFile, m, OrdenModo)
}

// SoloDosModos fuerza modo y banda válidos
func SoloDosModos(m map[string]string) {
	for k, v := range DefaultModo() {
		if _, ok := m[k]; !ok {
			m[k] = v
		}
	}
	if m["modo"] != "ssid_indep" {
		m["modo"] = "mismo_ssid"
	}
	if m["banda"] != "24g" {
		m["banda"] = "5g"
	}
	// El canal siempre debe pertenecer a la banda vigente: al cambiarla sin
	// canal nuevo, o con un valor viejo/DFS, se cae al default seguro.
	if !CanalValido(m["banda"], m["canal"]) {
		m["canal"] = CanalDefecto(m["banda"])
	}
	if m["uplink_tipo"] != "ethernet" {
		m["uplink_tipo"] = "usb"
	}
	if !ValidaUSBIf(m["uplink_usb_if"]) {
		m["uplink_usb_if"] = "auto"
	}
	if !ValidaSalidaAP(m["salida_ap"]) {
		m["salida_ap"] = "wifi"
	}
	// Un solo puerto Ethernet (end0): si el cable es la entrada de Internet,
	// no puede ser ademas el AP cableado.
	if m["uplink_tipo"] == "ethernet" {
		m["salida_ap"] = "wifi"
	}
}

// LeerIndep lee la configuración de red independiente
func LeerIndep() map[string]string {
	m := map[string]string{}
	b, err := os.ReadFile(IndFile)
	if err != nil {
		return m
	}
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		if i := strings.Index(l, "="); i > 0 {
			k := strings.TrimSpace(l[:i])
			v := strings.TrimSpace(l[i+1:])
			if len(v) >= 2 && v[0] == '"' && v[len(v)-1] == '"' {
				v = v[1 : len(v)-1]
			}
			m[k] = v
		}
	}
	return m
}

// EscribirIndep escribe la configuración de red independiente
func EscribirIndep(m map[string]string) error {
	return EscribirKV("/opt/orangepi-repeter/configs/independiente.conf", m, []string{"ssid", "pass"})
}

package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"repetidor/internal/config"
	"repetidor/internal/service"
)

func JsonResp(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}

func ErrorResponse(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

// Helper functions
func Run(cmd string, secs int) string {
	return service.Run(cmd, secs)
}

func RunOK(cmd string, secs int) bool {
	return service.RunOK(cmd, secs)
}

func Atoi(s string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}

func GetStatus(w http.ResponseWriter, r *http.Request) {
	est := service.Estado()
	JsonResp(w, est)
}

func GetModo(w http.ResponseWriter, r *http.Request) {
	m := config.LeerModo()
	config.SoloDosModos(m)
	ind := config.LeerKV("/opt/orangepi-repeter/configs/independiente.conf")
	modo := map[string]any{
		"modos": []map[string]string{
			{"id": "mismo_ssid", "nombre": "Mismo SSID del router",
				"desc": "El punto de acceso repite el nombre y la clave del router. Los dispositivos eligen automaticamente la senal mas intensa y no es necesario cambiar de red. Cada equipo recibe una direccion propia (10.42.0.x) y accede a Internet a traves del repetidor."},
			{"id": "ssid_indep", "nombre": "Red independiente",
				"desc": "El repetidor utiliza un nombre de red y una clave propios. Permite separar el trafico, aislar invitados o dar soporte a equipos antiguos. Es necesario seleccionar la red de forma explicita."},
		},
		"bandas": []map[string]string{
			{"id": "5g", "nombre": "5 GHz", "desc": "Mayor velocidad y menor alcance. Recomendado si se encuentra cerca de la placa."},
			{"id": "24g", "nombre": "2.4 GHz", "desc": "Mayor alcance y menor velocidad. Recomendado para cubrir otra habitacion o el patio."},
		},
		"aviso_puente":    "El modo puente no existe en esta placa: los drivers wifi no permiten enlistarse a un puente. Los modos disponibles son Mismo SSID y Red independiente.",
		"modo":            m["modo"],
		"banda":           m["banda"],
		"canal":           m["canal"],
		"canales":         config.CanalesPorBanda,
		"uplink_tipo":     m["uplink_tipo"],
		"uplink_usb_if":   m["uplink_usb_if"],
		"salida_ap":       m["salida_ap"],
		"eth":             service.InfoEthernet(),
		"usb_adaptadores": service.AdaptadoresUSB(),
		"ssid_indep":      ind["ssid"],
		// R-06: la clave del modo indep no viaja en claro por la API; el
		// panel solo necesita saber si ya hay una guardada.
		"pass_indep_cargada": ind["pass"] != "",
		"subnet":             "10.42.0.0/24",
		"rango_dhcp":         "10.42.0.10 - 10.42.0.254",
		"lease":              "12h",
		"ip_ap":              "10.42.0.1",
	}
	JsonResp(w, modo)
}

func PostModo(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Modo        string `json:"modo"`
		Banda       string `json:"banda"`
		Canal       string `json:"canal"`
		UplinkTipo  string `json:"uplink_tipo"`
		UplinkUSBIf string `json:"uplink_usb_if"`
		SalidaAP    string `json:"salida_ap"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		ErrorResponse(w, "peticion invalida", 400)
		return
	}
	in.Modo = strings.TrimSpace(in.Modo)
	in.Banda = strings.TrimSpace(in.Banda)
	in.Canal = strings.TrimSpace(in.Canal)
	in.UplinkTipo = strings.TrimSpace(in.UplinkTipo)
	in.UplinkUSBIf = strings.TrimSpace(in.UplinkUSBIf)
	in.SalidaAP = strings.TrimSpace(in.SalidaAP)

	switch in.Modo {
	case "mismo_ssid", "ssid_indep":
	case "misma_ip", "bridge", "puente", "":
		ErrorResponse(w, "El modo puente no existe en esta placa: los drivers wifi no permiten enlistarse a un puente. Los modos disponibles son Mismo SSID y Red independiente.", 400)
		return
	default:
		ErrorResponse(w, "modo desconocido: "+in.Modo, 400)
		return
	}
	if in.Banda != "5g" && in.Banda != "24g" {
		ErrorResponse(w, "banda desconocida: "+in.Banda+" (use 5g o 24g)", 400)
		return
	}
	if in.UplinkTipo == "" {
		in.UplinkTipo = "usb"
	}
	if in.UplinkTipo != "usb" && in.UplinkTipo != "ethernet" {
		ErrorResponse(w, "uplink_tipo desconocido: "+in.UplinkTipo+" (use usb o ethernet)", 400)
		return
	}
	if in.UplinkUSBIf == "" {
		in.UplinkUSBIf = "auto"
	}
	if !config.ValidaUSBIf(in.UplinkUSBIf) {
		ErrorResponse(w, "uplink_usb_if invalido: use auto o un dongle wlx de 12 digitos hex", 400)
		return
	}
	if in.SalidaAP == "" {
		in.SalidaAP = "wifi"
	}
	if !config.ValidaSalidaAP(in.SalidaAP) {
		ErrorResponse(w, "salida_ap desconocida: "+in.SalidaAP+" (use wifi, wifi_eth o eth)", 400)
		return
	}
	// Un solo puerto Ethernet: si end0 es la entrada de Internet, no puede
	// ser ademas el AP cableado.
	if in.UplinkTipo == "ethernet" && in.SalidaAP != "wifi" {
		ErrorResponse(w, "con uplink_tipo=ethernet, end0 es la entrada de Internet: salida_ap debe ser wifi", 400)
		return
	}

	m := config.LeerModo()
	// Canal: vacio = conservar el actual si sirve para la banda nueva; si no,
	// el default de la banda. Un canal explicito fuera de la lista blanca
	// (DFS, deshabilitado, de otra banda o no numerico) se rechaza.
	canal := in.Canal
	if canal == "" {
		canal = m["canal"]
		if !config.CanalValido(in.Banda, canal) {
			canal = config.CanalDefecto(in.Banda)
		}
	} else if !config.CanalValido(in.Banda, canal) {
		ErrorResponse(w, "canal no valido para "+in.Banda+": use "+
			strings.Join(config.CanalesPorBanda[in.Banda], ", ")+
			" (los canales DFS no funcionan en esta placa)", 400)
		return
	}

	prevModo, prevBanda, prevCanal := m["modo"], m["banda"], m["canal"]
	prevTipo, prevUSB, prevSalida := m["uplink_tipo"], m["uplink_usb_if"], m["salida_ap"]
	if prevModo == in.Modo && prevBanda == in.Banda && prevCanal == canal &&
		prevTipo == in.UplinkTipo && prevUSB == in.UplinkUSBIf && prevSalida == in.SalidaAP {
		JsonResp(w, map[string]any{
			"status": "sin_cambios", "modo": in.Modo, "banda": in.Banda, "canal": canal,
			"uplink_tipo": in.UplinkTipo, "uplink_usb_if": in.UplinkUSBIf, "salida_ap": in.SalidaAP,
		})
		return
	}
	m["modo"] = in.Modo
	m["banda"] = in.Banda
	m["canal"] = canal
	m["uplink_tipo"] = in.UplinkTipo
	m["uplink_usb_if"] = in.UplinkUSBIf
	m["salida_ap"] = in.SalidaAP
	if err := config.EscribirModo(m); err != nil {
		ErrorResponse(w, "no se puede escribir modo.conf: "+err.Error(), 500)
		return
	}

	JsonResp(w, map[string]any{
		"status": "aplicando", "modo": in.Modo, "banda": in.Banda, "canal": canal,
		"uplink_tipo": in.UplinkTipo, "uplink_usb_if": in.UplinkUSBIf, "salida_ap": in.SalidaAP,
		"anterior": map[string]string{
			"modo": prevModo, "banda": prevBanda, "canal": prevCanal,
			"uplink_tipo": prevTipo, "uplink_usb_if": prevUSB, "salida_ap": prevSalida,
		},
		"nota": "La red se corta unos segundos mientras se reconfigura. Esta pagina permanecera disponible.",
	})

	service.ReiniciarRepeter()
}

// validaIndep rechaza SSID/clave con metacaracteres de shell (A1): los
// valores viajan por modo.conf e independiente.conf y los scripts de arranque
// los leen al arrancar; aunque se guarden entre comillas, un $(...) o un
// backtick dentro del valor no puede llegar a interpretarse nunca.
func validaIndep(ssid, pass string) error {
	if n := len([]rune(ssid)); n < 1 || n > 32 {
		return fmt.Errorf("el nombre de red debe tener entre 1 y 32 caracteres")
	}
	if strings.ContainsAny(ssid, "\"\\\n\r\t") {
		return fmt.Errorf("el nombre de red tiene caracteres no permitidos")
	}
	if l := len([]rune(pass)); l < 8 || l > 63 {
		return fmt.Errorf("la clave debe tener entre 8 y 63 caracteres")
	}
	if strings.ContainsAny(pass, "\"\\\n\r\t") {
		return fmt.Errorf("la clave tiene caracteres no permitidos")
	}
	prohibidos := "$`;|&<>()\n\r#"
	if i := strings.IndexAny(ssid, prohibidos); i >= 0 {
		return fmt.Errorf("el nombre de red tiene caracteres no permitidos")
	}
	if i := strings.IndexAny(pass, prohibidos); i >= 0 {
		return fmt.Errorf("la clave tiene caracteres no permitidos")
	}
	// La comilla simple se permite: es valida en SSIDs/claves reales y con
	// el quoting actual (EscribirKV entre comillas dobles + parser kv) no
	// tiene efecto de expansion.
	return nil
}

func PostIndep(w http.ResponseWriter, r *http.Request) {
	var in struct {
		SSID string `json:"ssid"`
		Pass string `json:"pass"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		ErrorResponse(w, "peticion invalida", 400)
		return
	}
	in.SSID = strings.TrimSpace(in.SSID)
	in.Pass = strings.TrimSpace(in.Pass)
	// R-06: pass vacio = mantener la clave ya guardada (solo cambia el
	// SSID). Si nunca hubo clave, se exige.
	if in.Pass == "" {
		actual := config.LeerIndep()["pass"]
		if actual == "" {
			ErrorResponse(w, "falta la clave de la red independiente", 400)
			return
		}
		in.Pass = actual
	}
	if err := validaIndep(in.SSID, in.Pass); err != nil {
		ErrorResponse(w, err.Error(), 400)
		return
	}
	ind := config.LeerIndep()
	if ind["ssid"] == in.SSID && ind["pass"] == in.Pass {
		JsonResp(w, map[string]any{"status": "sin_cambios"})
		return
	}
	// Guardar independiente.conf (0600 via EscribirKV: lleva la pass)
	if err := config.EscribirIndep(map[string]string{"ssid": in.SSID, "pass": in.Pass}); err != nil {
		ErrorResponse(w, "no se puede escribir independiente.conf: "+err.Error(), 500)
		return
	}
	// Actualizar modo.conf tambien (A5: guardado con EscribirModo, 0600)
	m := config.LeerModo()
	m["ap_ssid_indep"] = in.SSID
	m["ap_pass_indep"] = in.Pass
	if err := config.EscribirModo(m); err != nil {
		ErrorResponse(w, "no se puede escribir modo.conf: "+err.Error(), 500)
		return
	}

	JsonResp(w, map[string]any{
		"status": "aplicando",
		"nota":   "La red se corta unos segundos mientras se reconfigura. Esta pagina permanecera disponible.",
	})
	// A5: el guardado debe aplicarse; antes el PostIndep no reiniciaba y el
	// SSID nuevo nunca llegaba al hostapd.
	service.ReiniciarRepeter()
}

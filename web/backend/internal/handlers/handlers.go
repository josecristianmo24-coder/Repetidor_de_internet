package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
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
	m["ap_pass_indep"] = ind["pass"]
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
		"aviso_puente": "El modo puente no existe en esta placa: los drivers wifi no permiten enlistarse a un puente. Los modos disponibles son Mismo SSID y Red independiente.",
		"modo":         config.LeerModo()["modo"],
		"banda":        config.LeerModo()["banda"],
		"ssid_indep":   config.LeerKV("/opt/orangepi-repeter/configs/independiente.conf")["ssid"],
		"pass_indep":   config.LeerKV("/opt/orangepi-repeter/configs/independiente.conf")["pass"],
		"subnet":       "10.42.0.0/24",
		"rango_dhcp":   "10.42.0.10 - 10.42.0.254",
		"lease":        "12h",
		"ip_ap":        "10.42.0.1",
	}
	JsonResp(w, modo)
}

func PostModo(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Modo  string `json:"modo"`
		Banda string `json:"banda"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		ErrorResponse(w, "peticion invalida", 400)
		return
	}
	in.Modo = strings.TrimSpace(in.Modo)
	in.Banda = strings.TrimSpace(in.Banda)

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

	m := config.LeerModo()
	prevModo, prevBanda := m["modo"], m["banda"]
	if prevModo == in.Modo && prevBanda == in.Banda {
		JsonResp(w, map[string]any{"status": "sin_cambios", "modo": in.Modo, "banda": in.Banda})
		return
	}
	m["modo"] = in.Modo
	m["banda"] = in.Banda
	// SoloDosModos
	if m["modo"] != "ssid_indep" {
		m["modo"] = "mismo_ssid"
	}
	if m["banda"] != "24g" {
		m["banda"] = "5g"
	}
	if err := config.EscribirModo(m); err != nil {
		ErrorResponse(w, "no se puede escribir modo.conf: "+err.Error(), 500)
		return
	}

	JsonResp(w, map[string]any{
		"status": "aplicando", "modo": in.Modo, "banda": in.Banda,
		"anterior": map[string]string{"modo": prevModo, "banda": prevBanda},
		"nota":     "La red se corta unos segundos mientras se reconfigura. Esta pagina permanecera disponible.",
	})

	go func() {
		Run("systemctl restart orangepi-repeter", 180)
	}()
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
	if n := len(in.SSID); n < 1 || n > 32 {
		ErrorResponse(w, "el nombre de red debe tener entre 1 y 32 caracteres", 400)
		return
	}
	if strings.ContainsAny(in.SSID, "\"\\\n\r\t") {
		ErrorResponse(w, "el nombre de red tiene caracteres no permitidos", 400)
		return
	}
	if l := len(in.Pass); l < 8 || l > 63 {
		ErrorResponse(w, "la clave debe tener entre 8 y 63 caracteres", 400)
		return
	}
	if strings.ContainsAny(in.Pass, "\"\\\n\r\t") {
		ErrorResponse(w, "la clave tiene caracteres no permitidos", 400)
		return
	}
	ind := map[string]string{}
	b, _ := os.ReadFile("/opt/orangepi-repeter/configs/independiente.conf")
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
			if k == "ssid" || k == "pass" {
				ind[k] = v
			}
		}
	}
	if ind["ssid"] == in.SSID && ind["pass"] == in.Pass {
		JsonResp(w, map[string]any{"status": "sin_cambios"})
		return
	}
	// Guardar independiente.conf
	os.WriteFile("/opt/orangepi-repeter/configs/independiente.conf", []byte(fmt.Sprintf("ssid=\"%s\"\npass=\"%s\"\n", in.SSID, in.Pass)), 0600)
	// Actualizar modo.conf tambien
	m := config.LeerModo()
	m["ap_ssid_indep"] = in.SSID
	m["ap_pass_indep"] = in.Pass
	// SoloDosModos
	if m["modo"] != "ssid_indep" {
		m["modo"] = "mismo_ssid"
	}
	if m["banda"] != "24g" {
		m["banda"] = "5g"
	}
	// Guardar modo.conf
	os.WriteFile("/opt/orangepi-repeter/configs/modo.conf", []byte(fmt.Sprintf("modo=\"%s\"\nbanda=\"%s\"\nap_ssid_indep=\"%s\"\nap_pass_indep=\"%s\"\nap_subnet=\"%s\"\nap_rango_ini=\"%s\"\nap_rango_fin=\"%s\"\nap_ip=\"%s\"\nap_lease=\"%s\"\n", m["modo"], m["banda"], m["ap_ssid_indep"], m["ap_pass_indep"], m["ap_subnet"], m["ap_rango_ini"], m["ap_rango_fin"], m["ap_ip"], m["ap_lease"])), 0644)

	JsonResp(w, map[string]any{"status": "guardado", "aplicar": "hace falta aplicar los cambios para que el AP lo tome"})
}

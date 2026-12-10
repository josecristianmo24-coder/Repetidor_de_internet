package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"repetidor/internal/config"
	"repetidor/internal/service"
)

type RedRouter struct {
	SSID  string
	Clave string
	BSSID string
	Linea int
}

func LeerRedes() []RedRouter {
	var l []RedRouter
	for i, ln := range strings.Split(service.Run("cat /opt/orangepi-repeter/configs/redes.conf", 8), "\n") {
		ln = strings.TrimSpace(ln)
		if ln == "" || strings.HasPrefix(ln, "#") {
			continue
		}
		f := strings.SplitN(ln, "|", 3)
		if len(f) < 2 {
			continue
		}
		limpia := func(s string) string { return strings.Trim(strings.TrimSpace(s), "\"") }
		r := RedRouter{SSID: limpia(f[0]), Clave: limpia(f[1]), Linea: i}
		if len(f) > 2 {
			r.BSSID = limpia(f[2])
		}
		l = append(l, r)
	}
	return l
}

func GuardarRedes(l []RedRouter) error {
	dir := filepath.Dir("/opt/orangepi-repeter/configs/redes.conf")
	_ = os.MkdirAll(dir, 0755)
	if _, err := os.Stat("/opt/orangepi-repeter/configs/redes.conf"); err == nil {
		sello := time.Now().Format("20060102-150405")
		if b, err := os.ReadFile("/opt/orangepi-repeter/configs/redes.conf"); err == nil {
			_ = os.WriteFile("/opt/orangepi-repeter/configs/redes.conf.bak-"+sello, b, 0600)
		}
		limpiarBackups(dir, "redes.conf.bak-", 5)
	}

	var sb strings.Builder
	sb.WriteString("# Redes del router a las que puede asociarse la placa.\n")
	sb.WriteString("# Formato: SSID|CLAVE|BSSID   (BSSID opcional)\n")
	sb.WriteString("# Gestionado desde la web. Editar a mano se pierde en el proximo guardado.\n")
	sb.WriteString("# El BSSID ancla la asociacion: en modo Mismo SSID evita que la\n")
	sb.WriteString("# placa se conecte a su propio punto de acceso.\n")
	for _, r := range l {
		sb.WriteString(r.SSID + "|" + r.Clave)
		if r.BSSID != "" {
			sb.WriteString("|" + r.BSSID)
		}
		sb.WriteString("\n")
	}

	tmp := "/opt/orangepi-repeter/configs/redes.conf.tmp"
	if err := os.WriteFile(tmp, []byte(sb.String()), 0600); err != nil {
		return err
	}
	return os.Rename(tmp, "/opt/orangepi-repeter/configs/redes.conf")
}

func limpiarBackups(dir, prefijo string, max int) {
	ds, _ := os.ReadDir(dir)
	var baks []string
	for _, d := range ds {
		if !d.IsDir() && strings.HasPrefix(d.Name(), prefijo) {
			baks = append(baks, d.Name())
		}
	}
	if len(baks) <= max {
		return
	}
	for _, b := range baks[:len(baks)-max] {
		_ = os.Remove(filepath.Join(dir, b))
	}
}

func ValidaRed(ssid, clave, bssid string) string {
	if n := len(ssid); n < 1 || n > 32 {
		return "el nombre de la red debe tener entre 1 y 32 caracteres"
	}
	if strings.ContainsAny(ssid, "\"\\\n\r\t|") {
		return "el nombre de la red no puede contener comillas, barras invertidas ni el simbolo |"
	}
	if l := len(clave); l < 8 || l > 63 {
		return "la clave debe tener entre 8 y 63 caracteres"
	}
	if strings.ContainsAny(clave, "\"\\\n\r\t") {
		return "la clave no puede contener comillas, barras invertidas ni saltos de linea"
	}
	if bssid != "" {
		if len(bssid) != 17 {
			return "el BSSID debe tener el formato aa:bb:cc:dd:ee:ff"
		}
		for i := 0; i < len(bssid); i++ {
			c := bssid[i]
			okHex := c >= '0' && c <= '9' || c >= 'a' && c <= 'f'
			okSep := c == ':' && i%3 == 2
			if !okHex && !okSep {
				return "el BSSID debe tener el formato aa:bb:cc:dd:ee:ff"
			}
		}
	}
	return ""
}

func GetRedes(w http.ResponseWriter, r *http.Request) {
	// Con uplink por cable no hay red Wi-Fi activa a la cual pertenecer.
	activa := false
	ssidActivo := ""
	if config.LeerModo()["uplink_tipo"] != "ethernet" {
		activa = service.RunOK("iw dev "+config.IfSubida()+" link 2>/dev/null | grep -q '^Connected to'", 8)
		if activa {
			ssidActivo = strings.TrimSpace(service.Run("iw dev "+config.IfSubida()+" link 2>/dev/null | awk -F': ' '/SSID:/{print $2}'", 8))
		}
	}
	rs := LeerRedes()
	l := make([]map[string]any, 0, len(rs))
	for i, r := range rs {
		l = append(l, map[string]any{
			"indice": i,
			"ssid":   r.SSID,
			"clave":  "oculta",
			"bssid":  r.BSSID,
			"activa": r.SSID == ssidActivo,
		})
	}
	JsonResp(w, l)
}

func PostRedes(w http.ResponseWriter, r *http.Request) {
	var in struct {
		SSID  string `json:"ssid"`
		Clave string `json:"clave"`
		BSSID string `json:"bssid"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&in); err != nil {
		ErrorResponse(w, "peticion invalida", 400)
		return
	}
	in.SSID = strings.TrimSpace(in.SSID)
	in.Clave = strings.TrimSpace(in.Clave)
	in.BSSID = strings.ToLower(strings.TrimSpace(in.BSSID))

	if msg := ValidaRed(in.SSID, in.Clave, in.BSSID); msg != "" {
		ErrorResponse(w, msg, 400)
		return
	}

	l := LeerRedes()
	existente := -1
	for i, r := range l {
		if r.SSID == in.SSID {
			existente = i
			break
		}
	}
	accion := "agregada"
	if existente >= 0 {
		l[existente].Clave = in.Clave
		l[existente].BSSID = in.BSSID
		accion = "actualizada"
	} else {
		l = append(l, RedRouter{SSID: in.SSID, Clave: in.Clave, BSSID: in.BSSID})
	}

	if err := GuardarRedes(l); err != nil {
		ErrorResponse(w, "no se puede guardar la red: "+err.Error(), 500)
		return
	}

	JsonResp(w, map[string]any{
		"status": "aplicando",
		"accion": accion,
		"ssid":   in.SSID,
		"indice": existente,
		"nota": "Se reintenta la asociacion con el router. La subida se corta " +
			"unos segundos y vuelve sola; el AP tambien se reinicia y tarda " +
			"15-30 segundos en volver.",
	})

	service.ReiniciarRepeter()
}

func DelRedes(w http.ResponseWriter, r *http.Request) {
	idx, err := strconv.Atoi(r.URL.Query().Get("indice"))
	if err != nil || idx < 0 {
		ErrorResponse(w, "hace falta un indice de red valido", 400)
		return
	}
	l := LeerRedes()
	if idx >= len(l) {
		ErrorResponse(w, "esa red ya no existe", 404)
		return
	}
	ssid := l[idx].SSID
	l = append(l[:idx:idx], l[idx+1:]...)
	if err := GuardarRedes(l); err != nil {
		ErrorResponse(w, "no se puede guardar: "+err.Error(), 500)
		return
	}
	JsonResp(w, map[string]any{
		"status": "aplicando", "accion": "eliminada", "ssid": ssid,
		"nota": "Se reintenta la asociacion con el router. La subida se corta " +
			"unos segundos y vuelve sola; el AP tambien se reinicia y tarda " +
			"15-30 segundos en volver.",
	})
	service.ReiniciarRepeter()
}

func GetEscanea(w http.ResponseWriter, r *http.Request) {
	iface := config.IfSubida()
	if config.LeerModo()["uplink_tipo"] == "ethernet" {
		// wlan0 esta ocupada por hostapd; se escanea con un dongle USB libre.
		iface = ""
		for _, a := range service.AdaptadoresUSB() {
			if n, _ := a["interfaz"].(string); n != "" {
				iface = n
				break
			}
		}
		if iface == "" {
			ErrorResponse(w, "no hay adaptador USB Wi-Fi conectado para escanear. El uplink es por cable y wlan0 esta ocupada por el punto de acceso.", 503)
			return
		}
	}
	sal := service.Run("iw dev "+iface+" scan 2>/dev/null | grep -E '^BSS|^\\s+(SSID|signal|freq:)'", 20)
	if strings.TrimSpace(sal) == "" {
		ErrorResponse(w, "no se pudo escanear. Puede que la placa este reasociando en este momento, o que la interfaz este ocupada. Vuelva a intentarlo en unos segundos o escriba el nombre a mano.", 503)
		return
	}
	type Vista struct {
		BSSID string `json:"BSSID"`
		SSID  string `json:"SSID"`
		Senal string `json:"Senal"`
		Freq  string `json:"Freq"`
		Canal string `json:"Canal"`
		DBm   int    `json:"DBm"`
	}
	var out []Vista
	var v Vista
	volcar := func() {
		if v.BSSID == "" || v.SSID == "" {
			return
		}
		v.Senal = strings.TrimSpace(strings.Replace(v.Senal, "dBm", "", 1))
		v.Freq = strings.TrimSpace(v.Freq)
		if hz, err := strconv.Atoi(v.Freq); err == nil {
			if hz >= 2412 && hz <= 2472 {
				v.Canal = strconv.Itoa((hz - 2407) / 5)
			} else if hz > 5000 {
				v.Canal = strconv.Itoa((hz - 5000) / 5)
			}
		}
		if db, err := strconv.Atoi(v.Senal); err == nil {
			v.DBm = db
		}
		out = append(out, v)
		v = Vista{}
	}
	for _, ln := range strings.Split(sal, "\n") {
		t := strings.TrimSpace(ln)
		switch {
		case strings.HasPrefix(t, "BSS "):
			volcar()
			v.BSSID = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(t, "BSS ")))
			v.BSSID = strings.Fields(v.BSSID + " ")[0]
		case strings.HasPrefix(t, "SSID:"):
			v.SSID = strings.TrimSpace(strings.TrimPrefix(t, "SSID:"))
		case strings.HasPrefix(t, "signal:"):
			v.Senal = strings.TrimSpace(strings.TrimPrefix(t, "signal:"))
		case strings.HasPrefix(t, "freq:"):
			v.Freq = strings.TrimSpace(strings.TrimPrefix(t, "freq:"))
		}
	}
	volcar()
	if out == nil {
		out = []Vista{}
	}
	actual := BssidActual()
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].BSSID == actual {
			return true
		}
		if out[j].BSSID == actual {
			return false
		}
		return out[i].DBm > out[j].DBm
	})
	JsonResp(w, out)
}

func BssidActual() string {
	return strings.ToLower(strings.TrimSpace(service.Run("iw dev "+config.IfSubida()+" link 2>/dev/null | awk '/BSSID:/{print $2}'", 8)))
}

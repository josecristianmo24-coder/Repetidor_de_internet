// Backend web del repetidor.
//
// Sirve una unica pagina y una API JSON protegida con clave. La sesion vive en
// memoria: si el servicio se reinicia, hay que volver a entrar.
//
// El modo puente NO existe. Se intento y los tres drivers wifi de la placa
// (rt2800usb, Unisoc y rtl8192eu) responden "Device does not allow enslaving to
// a bridge". Ademas un AP repitiendo el SSID del router sin puente real es un
// senuelo que corta internet a quien se conecte por roaming, asi que la API lo
// rechaza explicitamente en lugar de solo no ofrecerlo.
package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	puerto     = ":8080"
	baseDir    = "/opt/orangepi-repeter"
	confDir    = baseDir + "/configs"
	modoFile   = confDir + "/modo.conf"
	indFile    = confDir + "/independiente.conf"
	redesFile  = confDir + "/redes.conf"
	authFile   = confDir + "/webauth.conf"
	logRepetor = "/var/log/repetidor.log"
	servicio   = "orangepi-repeter"
	ifSubida   = "wlx000c43af05e7"
	ifAP       = "wlan0"
	ifRespaldo = "wlxccbabd6ea9e9"
	cookieName = "repeter_sesion"
	sesionTTL  = 12 * time.Hour
	maxSalida  = 24000
)

// ------------------------------------------------------------------ utilidades

func run(cmd string, secs int) string {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(secs)*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, "/bin/sh", "-c", cmd)
	out, err := c.CombinedOutput()
	s := strings.TrimRight(string(out), "\n")
	if err != nil && s == "" {
		return "(sin salida) " + err.Error()
	}
	return s
}

// runOK devuelve si el comando terminó bien. No sirve usar run() para esto:
// los chequeos de salud redirigen la salida a /dev/null, así que no hay nada
// que comparar con "0" y el código de salida es lo único fiable.
func runOK(cmd string, secs int) bool {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(secs)*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "/bin/sh", "-c", cmd).Run() == nil
}

func atoi(s string) int { n, _ := strconv.Atoi(strings.TrimSpace(s)); return n }

// freqMHz a numero de canal wifi (2.4 GHz cada 5 MHz desde 2412, 5 GHz igual)
func freqACanal(freq int) int {
	switch {
	case freq >= 2400 && freq <= 2500:
		return (freq - 2407) / 5
	case freq >= 4900 && freq <= 5900:
		return (freq - 5000) / 5
	}
	return 0
}

func jsonResp(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}

func errResp(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func leerKV(ruta string) map[string]string {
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

func escribirKV(ruta string, m map[string]string, orden []string) error {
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
	if err := os.WriteFile(tmp, []byte(sb.String()), 0644); err != nil {
		return err
	}
	return os.Rename(tmp, ruta)
}

// -------------------------------------------------------------------- sesion

type sesiones struct {
	mu sync.Mutex
	m  map[string]time.Time
}

func newSesiones() *sesiones { return &sesiones{m: map[string]time.Time{}} }

func (s *sesiones) crear() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	tok := hex.EncodeToString(b)
	s.mu.Lock()
	s.m[tok] = time.Now().Add(sesionTTL)
	s.mu.Unlock()
	return tok
}

func (s *sesiones) valido(tok string) bool {
	if tok == "" {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	exp, ok := s.m[tok]
	if !ok {
		return false
	}
	if time.Now().After(exp) {
		delete(s.m, tok)
		return false
	}
	return true
}

func (s *sesiones) borrar(tok string) {
	s.mu.Lock()
	delete(s.m, tok)
	s.mu.Unlock()
}

func (s *sesiones) limpiar() {
	s.mu.Lock()
	for k, e := range s.m {
		if time.Now().After(e) {
			delete(s.m, k)
		}
	}
	s.mu.Unlock()
}

var ses = newSesiones()

// ---------------------------------------------------------------------- auth

var hashClave []byte

func cargarHash() error {
	b, err := os.ReadFile(authFile)
	if err != nil {
		return fmt.Errorf("no se puede leer %s: %v", authFile, err)
	}
	h := strings.TrimSpace(string(b))
	if len(h) != 64 {
		return fmt.Errorf("%s debe contener un hash sha256 de 64 caracteres", authFile)
	}
	raw, err := hex.DecodeString(h)
	if err != nil {
		return fmt.Errorf("hash invalido en %s", authFile)
	}
	hashClave = raw
	return nil
}

func claveCorrecta(p string) bool {
	sum := sha256.Sum256([]byte(p))
	return subtle.ConstantTimeCompare(sum[:], hashClave) == 1
}

// limita los intentos de entrada para que la clave no se pueda adivinar a fuerza
type limiter struct {
	mu       sync.Mutex
	intentos map[string][]time.Time
}

func newLimiter() *limiter {
	return &limiter{intentos: map[string][]time.Time{}}
}

// permite deja pasar un intento. Devuelve false con los segundos restantes
// cuando la IP ya quemó sus 6 intentos en los últimos 10 minutos.
func (l *limiter) permite(ip string) (bool, int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	ahora := time.Now()
	previos := l.intentos[ip]
	limpia := make([]time.Time, 0, len(previos))
	for _, t := range previos {
		if ahora.Sub(t) < 10*time.Minute {
			limpia = append(limpia, t)
		}
	}
	if len(limpia) >= 6 {
		espera := int((10*time.Minute - ahora.Sub(limpia[0])).Seconds()) + 1
		l.intentos[ip] = limpia
		return false, espera
	}
	l.intentos[ip] = append(limpia, ahora)
	return true, 0
}

func (l *limiter) exito(ip string) {
	l.mu.Lock()
	delete(l.intentos, ip)
	l.mu.Unlock()
}

var lim = newLimiter()

func sesionDe(r *http.Request) string {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return ""
	}
	return c.Value
}

func requiereAuth(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !ses.valido(sesionDe(r)) {
			errResp(w, "sesion no valida o vencida", 401)
			return
		}
		h(w, r)
	}
}

// --------------------------------------------------------------------- estado

func infoIf(iface string) map[string]any {
	m := map[string]any{
		"interfaz":   iface,
		"ip":         "",
		"mac":        "",
		"subnet":     "",
		"estado":     "abajo",
		"ssid":       "",
		"bssid":      "",
		"senal":      "",
		"canal":      0,
		"frecuencia": "",
		"tx_bitrate": "",
		"rx_bitrate": "",
	}
	if ip := run(fmt.Sprintf("ip -4 addr show dev %s 2>/dev/null | awk '/inet /{print $2}'", iface), 6); ip != "" {
		m["ip"] = ip
		if p := strings.SplitN(ip, "/", 2); len(p) == 2 {
			m["subnet"] = p[1]
		}
	}
	if mac := run(fmt.Sprintf("cat /sys/class/net/%s/address 2>/dev/null", iface), 5); mac != "" {
		m["mac"] = mac
	}
	if runOK(fmt.Sprintf("ip link show dev %s 2>/dev/null | grep -q 'state UP'", iface), 6) {
		m["estado"] = "arriba"
	}

	link := run(fmt.Sprintf("iw dev %s link 2>/dev/null", iface), 8)
	if strings.Contains(link, "Not connected") || link == "" {
		if runOK(fmt.Sprintf("iw dev %s info 2>/dev/null | grep -q 'type AP'", iface), 6) {
			m["modo_wifi"] = "AP"
		} else if runOK(fmt.Sprintf("iw dev %s info 2>/dev/null | grep -q 'type managed'", iface), 6) {
			m["modo_wifi"] = "estacion"
		}
		return m
	}
	if runOK(fmt.Sprintf("iw dev %s info 2>/dev/null | grep -q 'type AP'", iface), 6) {
		m["modo_wifi"] = "AP"
	} else {
		m["modo_wifi"] = "estacion"
	}
	// Esta version de iw no imprime linea "BSSID:"; el BSSID va en la de
	// "Connected to 38:4c:90:d3:72:f0 (on wlx...)".
	if b := run(fmt.Sprintf("iw dev %s link 2>/dev/null | sed -n 's/^Connected to \\([0-9a-f:]\\{17\\}\\).*/\\1/p'", iface), 8); b != "" {
		m["bssid"] = b
	}
	for _, l := range strings.Split(link, "\n") {
		l = strings.TrimSpace(l)
		switch {
		case strings.HasPrefix(l, "SSID:"):
			m["ssid"] = strings.TrimSpace(strings.TrimPrefix(l, "SSID:"))
		case strings.HasPrefix(l, "signal:"):
			m["senal"] = strings.TrimSpace(strings.TrimPrefix(l, "signal:"))
		case strings.HasPrefix(l, "freq:"):
			f := strings.TrimSpace(strings.TrimPrefix(l, "freq:"))
			m["frecuencia"] = f
			if c := freqACanal(atoi(strings.Fields(f + " ")[0])); c > 0 {
				m["canal"] = c
			}
		case strings.HasPrefix(l, "tx bitrate:"):
			m["tx_bitrate"] = strings.TrimSpace(strings.TrimPrefix(l, "tx bitrate:"))
		case strings.HasPrefix(l, "rx bitrate:"):
			m["rx_bitrate"] = strings.TrimSpace(strings.TrimPrefix(l, "rx bitrate:"))
		}
	}
	return m
}

type station struct {
	MAC    string `json:"mac"`
	Signal string `json:"signal"`
	Rx     string `json:"rx"`
	Tx     string `json:"tx"`
	Segs   string `json:"segundos"`
}

func estaciones() []station {
	out := run(fmt.Sprintf("iw dev %s station dump 2>/dev/null", ifAP), 10)
	var l []station
	var cur *station
	for _, ln := range strings.Split(out, "\n") {
		t := strings.TrimSpace(ln)
		if strings.HasPrefix(t, "Station ") {
			l = append(l, station{MAC: strings.TrimSuffix(strings.TrimPrefix(t, "Station "), " ")})
			cur = &l[len(l)-1]
			continue
		}
		if cur == nil {
			continue
		}
		switch {
		case strings.HasPrefix(t, "signal:"):
			cur.Signal = strings.TrimSpace(strings.TrimPrefix(t, "signal:"))
		case strings.HasPrefix(t, "rx bytes:"):
			cur.Rx = strings.TrimSpace(strings.TrimPrefix(t, "rx bytes:"))
		case strings.HasPrefix(t, "tx bytes:"):
			cur.Tx = strings.TrimSpace(strings.TrimPrefix(t, "tx bytes:"))
		case strings.HasPrefix(t, "connected time:"):
			cur.Segs = strings.TrimSpace(strings.TrimPrefix(t, "connected time:"))
		}
	}
	if l == nil {
		l = []station{}
	}
	return l
}

type lease struct {
	IP      string `json:"ip"`
	MAC     string `json:"mac"`
	Nombre  string `json:"nombre"`
	Cliente string `json:"host_id"`
}

func leases() []lease {
	out := run("cat /var/lib/misc/dnsmasq.leases 2>/dev/null", 8)
	var l []lease
	for _, ln := range strings.Split(out, "\n") {
		f := strings.Fields(ln)
		// Formato real: vencimiento  mac  ip  hostnbr  [client-id]
		if len(f) < 4 {
			continue
		}
		l = append(l, lease{IP: f[2], MAC: f[1], Nombre: f[3]})
	}
	if l == nil {
		l = []lease{}
	}
	return l
}

// clientes junta tres fuentes porque ninguna alcanza sola:
//
//   - station dump: da senal/rx/tx/tiempo, pero el driver Unisoc en modo AP lo
//     devuelve vacio (por eso la web mostraba "Clientes: 0" con un equipo unido).
//   - ARP en wlan0: confirma quien esta asociado y con actividad reciente.
//   - leases de dnsmasq: dan el nombre del equipo.
//
// Resultado: se listan los que el driver ve o los que estan "vivos" en una de
// las otras dos fuentes. Siempre que hay algo conectado, la web lo muestra.
func clientes() []map[string]string {
	ests := estaciones()
	ls := leases()
	arp := run("ip neigh show dev "+ifAP+" 2>/dev/null", 8)
	todos := map[string]map[string]string{}
	add := func(m, ip, host string) {
		m = strings.ToLower(m)
		if todos[m] == nil {
			todos[m] = map[string]string{"mac": m, "ip": ip, "host": host, "senal": "", "rx": "", "tx": "", "conectado": ""}
			return
		}
		if ip != "" {
			todos[m]["ip"] = ip
		}
		if host != "" {
			todos[m]["host"] = host
		}
	}
	for _, e := range ests {
		ip, host := "", ""
		for _, d := range ls {
			if strings.EqualFold(d.MAC, e.MAC) {
				ip, host = d.IP, d.Nombre
				break
			}
		}
		add(e.MAC, ip, host)
		todos[strings.ToLower(e.MAC)]["senal"] = e.Signal
		todos[strings.ToLower(e.MAC)]["rx"] = e.Rx
		todos[strings.ToLower(e.MAC)]["tx"] = e.Tx
		todos[strings.ToLower(e.MAC)]["conectado"] = e.Segs
	}
	// ARP: "10.42.0.20 lladdr c8:94:... REACHABLE" -> ip en f[0], mac en f[2]
	for _, ln := range strings.Split(arp, "\n") {
		f := strings.Fields(ln)
		if len(f) < 4 || !strings.Contains(ln, " lladdr ") {
			continue
		}
		add(f[2], f[0], "")
	}
	// Leases recientes: sirven para nombrar y para no perder al que esta quieto.
	for _, d := range ls {
		if len(d.MAC) < 17 {
			continue
		}
		add(d.MAC, d.IP, d.Nombre)
	}
	var out []map[string]string
	for _, v := range todos {
		out = append(out, v)
	}
	if out == nil {
		out = []map[string]string{}
	}
	return out
}

func tempCPU() string {
	v := run("cat /sys/class/thermal/thermal_zone0/temp 2>/dev/null", 5)
	n := atoi(v)
	if n <= 0 {
		return ""
	}
	if n > 1000 {
		n = n / 1000
	}
	return strconv.Itoa(n) + " °C"
}

// df -h / -> Filesystem Size Used Avail Use% Mounted
func usoDisco() string {
	l := strings.Fields(run("df -h / | tail -1", 6))
	if len(l) < 5 {
		return ""
	}
	return l[2] + " de " + l[1] + " (" + l[4] + ")"
}

// infoAP rellena lo que iw no muestra en una interfaz gestionada por hostapd:
// el SSID, la banda y el canal salen de hostapd.conf, que es la fuente real de
// lo que se está emitiendo.
func infoAP() map[string]any {
	m := infoIf(ifAP)
	conf := leerKV(filepath.Join(confDir, "hostapd.conf"))
	if v, ok := conf["ssid"]; ok {
		m["ssid"] = v
	}
	if v, ok := conf["channel"]; ok {
		if c := atoi(v); c > 0 {
			m["canal"] = c
		}
	}
	switch conf["hw_mode"] {
	case "a":
		m["banda"] = "5 GHz"
	case "g":
		m["banda"] = "2.4 GHz"
	}
	if v, ok := conf["wpa"]; ok {
		m["seguridad"] = "WPA" + v + "/PSK"
	}
	// En una interfaz en modo AP, "iw dev X link" sale "Not connected" (el AP no
	// se asocia a nadie), asi que el BSSID y la frecuencia nunca se llenan. Para
	// un AP el BSSID ES la MAC de la interfaz, y la frecuencia sale del canal que
	// hostapd esta emitiendo. Sin esto la web no puede mostrar el BSSID, que es
	// justo el dato que hace falta para anclar un equipo al repetidor.
	if b, ok := m["bssid"].(string); ok && b == "" {
		if mac, ok := m["mac"].(string); ok {
			m["bssid"] = mac
		}
	}
	if c, ok := m["canal"].(int); ok && c > 0 {
		if f := canalAFrec(c); f > 0 {
			m["frecuencia"] = fmt.Sprintf("%d MHz", f)
		}
	}
	// iw sigue siendo la fuente de verdad para la banda: si el hardware no la
	// soporta, hostapd no arranca y conviene verlo.
	if b, ok := m["frecuencia"].(string); ok && b != "" {
		f := atoi(strings.Fields(b + " ")[0])
		if f > 4900 {
			m["banda"] = "5 GHz"
		} else if f > 2400 {
			m["banda"] = "2.4 GHz"
		}
	}
	return m
}

// canalAFrec devuelve la frecuencia central en MHz de un canal WiFi, para
// 2.4 GHz y 5 GHz. Los canales validos van de 1 a 14 y de 36 a 165.
func canalAFrec(c int) int {
	switch {
	case c >= 2412 && c <= 2472:
		return 2407 + c*5
	case c == 2484:
		return 2484
	case c >= 36 && c <= 165:
		return 5000 + c*5
	}
	return 0
}

func estado() map[string]any {
	sub := infoIf(ifSubida)
	ap := infoAP()

	if gw := run("ip route show default 2>/dev/null | awk 'NR==1{print $3}'", 6); gw != "" {
		sub["gateway"] = gw
	} else {
		sub["gateway"] = ""
	}

	modo := leerKV(modoFile)
	modoActual := modo["modo"]
	banda := modo["banda"]

	est := map[string]any{
		"uplink":          sub,
		"ap":              ap,
		"modo":            modoActual,
		"banda":           banda,
		"subred_clientes": modo["ap_subnet"] + ".0/24",
		"sistema": map[string]string{
			"uptime":   run("uptime -p 2>/dev/null | sed 's/^up //'", 6),
			"cpu":      strings.TrimSpace(run("top -bn1 | grep '%Cpu' | awk '{print $2\"% user, \"$4\"% sys\"}'", 10)),
			"ram":      run("free -m | awk '/^Mem:/{printf \"%d MB de %d MB\", $3, $2}'", 6),
			"temp":     tempCPU(),
			"disco":    usoDisco(),
			"kernel":   run("uname -r", 5),
			"uptime_s": run("cut -d. -f1 /proc/uptime", 5),
		},
	}

	salud := map[string]any{
		"uplink":   sub["ssid"] != "",
		"internet": runOK("ping -c1 -W4 8.8.8.8 >/dev/null 2>&1", 8),
		"ap":       runOK("pgrep -f 'hostapd .*hostapd.conf' >/dev/null", 6),
		"dnsmasq":  runOK("pgrep -x dnsmasq >/dev/null", 6),
		// El proceso vivo no alcanza. El fallo real fue dnsmasq corriendo con
		// port=0: associated, con IP, ruteando bien y sin DNS, o sea "con barras
		// y sin internet". Hay que preguntarle al socket, no al proceso.
		"dhcp":     runOK("ss -lun 2>/dev/null | grep -q ':67 '", 6),
		"dns":      runOK("ss -lun 2>/dev/null | grep -q ':53 '", 6),
		"servicio": run("systemctl is-active "+servicio, 8),
		"nat":      strings.TrimSpace(run("iptables -t nat -L POSTROUTING -n 2>/dev/null | grep -c MASQUERADE", 8)),
		"puente":   run("ip -br link show br0 2>&1 | head -1", 6),
		"hora":     run("date '+%F %T %Z'", 5),
		"web":      "ok",
	}
	// "sin_referencia" no se esconde en un false: es un tercer estado, para que
	// el frontend pueda decir "no se pudo comprobar" en vez de "Incorrecto". Se
	// calcula una sola vez: la comparacion contra la referencia hace un curl con
	// 6 s de espera y llamarla dos veces duplica ese costo, aparte de poder dar
	// dos respuestas distintas en la misma respuesta.
	estado := relojEstado()
	salud["reloj_estado"] = estado
	switch estado {
	case "ok":
		salud["reloj_ok"] = true
	case "desfasado":
		salud["reloj_ok"] = false
	default:
		salud["reloj_ok"] = nil
	}
	internet := salud["internet"].(bool)

	// Latencia: una sola micro-muestra (tres pings, 200 ms de separación al
	// salto que da salida a Internet) que se reutiliza para jitter y pérdida.
	// Sin salida se manda -1 o nulo; el frontend muestra "—", nunca un cero que
	// se lea como "0 ms".
	ms, jit, perd := -1, -1, 0
	if internet {
		ms, jit, perd = medicionPing()
	}
	salud["latencia_ms"] = ms

	cs := clientes()
	est["clientes"] = cs
	est["salud"] = salud
	est["ap_calidad"] = apCalidad(internet, ms, jit, perd, sub, len(cs))
	est["diagnostico"] = diagnostico(salud, sub, ap)
	return est
}

// ----------------------------------------------------------- diagnóstico

// diagnostico arma el bloque con el que el panel se convierte en la puerta de
// entrada cuando algo no anda.
//
// Existe por una razón concreta: si la placa no logra asociarse al router, la
// laptop ya no la alcanza en 192.168.0.19, porque esa dirección se la daba el
// router. La única red desde la que se sigue viendo la web es la del punto de
// acceso. Decirlo, con la dirección exacta y los pasos, evita el viaje por el
// cable serie solo para averiguar que la placa estaba bien y el router no se
// veía.
//
// Regla del mismo origen que ap_calidad: lo que no se sabe no se inventa. Si no
// se puede afirmar una causa, se dice el sintoma y se ofrecen las comprobaciones
// en orden, no un diagnostico inventado.
func diagnostico(salud map[string]any, sub, ap map[string]any) map[string]any {
	str := func(m map[string]any, k string) string { v, _ := m[k].(string); return v }
	apSSID, upSSID := str(ap, "ssid"), str(sub, "ssid")

	// Direcciones por las que la web responde AHORA MISMO. Es lo primero que
	// hace falta cuando algo falla: saber dónde abrirla.
	var dirs []map[string]string
	if ip := str(ap, "ip"); ip != "" && salud["ap"] == true {
		if i := strings.IndexByte(ip, '/'); i > 0 {
			ip = ip[:i]
		}
		nota := "Desde la red del punto de acceso"
		if apSSID != "" {
			nota += " «" + apSSID + "»"
		}
		dirs = append(dirs, map[string]string{"url": "http://" + ip + ":8080", "nota": nota})
	}
	if ip := str(sub, "ip"); ip != "" {
		if i := strings.IndexByte(ip, '/'); i > 0 {
			ip = ip[:i]
		}
		nota := "Desde la red del router"
		if upSSID != "" {
			nota += " «" + upSSID + "»"
		}
		dirs = append(dirs, map[string]string{"url": "http://" + ip + ":8080", "nota": nota})
	}
	if dirs == nil {
		dirs = []map[string]string{}
	}

	d := map[string]any{
		"ok":          salud["uplink"] == true && salud["internet"] == true,
		"direcciones": dirs,
	}

	// Casos, del mas grave al menos. El primero que se cumple es el que se
	// muestra: si no hay salida a Internet, da igual que el DNS tambien falle.
	switch {
	case salud["ap"] != true:
		d["motivo"] = "ap_caido"
		d["titulo"] = "El punto de acceso está detenido"
		d["detalle"] = "La placa no está emitiendo su red wifi, así que no hay forma de conectarse a ella para mirarla. El servicio del repetidor se reinicia solo cada 15 segundos; si sigue así, hay que reiniciarlo a mano."
		d["pasos"] = []string{
			"Espere unos segundos: el servicio del repetidor se reinicia solo y levanta la red.",
			"Pulse «Reiniciar» en la sección Sistema de esta misma página (apartado Mantenimiento).",
			"Si continúa, reinicie la placa. Con ella apagada, espere 15 segundos antes de volver a encenderla.",
			"Con la placa encendida pero sin la tarjeta USB del router, esto es lo esperado: la web funciona igual y aparece aquí mismo.",
		}

	case salud["uplink"] != true:
		d["motivo"] = "sin_asociacion"
		d["titulo"] = "No hay señal del router"
		if upSSID != "" {
			d["detalle"] = "La placa está encendida y su red wifi funciona, pero no logra conectarse con el router «" + upSSID + "». Se intentará de nuevo cada 15 segundos."
		} else {
			d["detalle"] = "La placa está encendida y su red wifi funciona, pero no encuentra ninguna red del router a la que conectarse. Se intentará de nuevo cada 15 segundos."
		}
		d["pasos"] = []string{
			"Compruebe que el router está encendido y que su luz de Internet no está en rojo.",
			"Acerque la placa al router o compruebe que no hay paredes de hormigón o metal en medio.",
			"Compruebe en la sección Sistema, apartado «Redes del router», que la red de este router está anotada. Si no está, agréguela con «Escanear redes» o escríbala a mano: ese apartado es el que guarda las redes a las que la placa puede conectarse.",
			"Pulse «Reiniciar» en la sección Sistema (apartado Mantenimiento) para forzar un intento inmediato.",
			"Mientras tanto puede seguir usando la red del punto de acceso: transmite, aunque no tenga salida a Internet.",
		}

	case salud["internet"] != true:
		d["motivo"] = "sin_internet"
		d["titulo"] = "La placa se conecta al router pero no sale a Internet"
		d["detalle"] = "La placa ve el router y tiene dirección propia, pero no consigue salir. Lo más probable es que el equipo esté bloqueado por el cable del router, no por la placa."
		d["pasos"] = []string{
			"Cualquier equipo de la red del punto de acceso tiene internet y la placa no: la avería está en el cable o en el router, no en el repetidor.",
			"Revise el cable de red del router y reinicie el router.",
			"Pulse «Reiniciar» en la sección Sistema (apartado Mantenimiento): vuelve a armar la traducción de direcciones.",
			"Revise el detalle de comprobaciones al final de esta misma página, que señala qué comprobación concreta falla.",
		}

	case salud["dns"] == false:
		d["motivo"] = "sin_dns"
		d["titulo"] = "Hay enlace, pero los sitios no cargan"
		d["detalle"] = "La placa se conecta al router y tiene salida, pero el resolvedor de nombres no responde. Los equipos obtienen dirección pero no pueden abrir páginas: es el fallo del hallazgo 12, y no se ve en la prueba de conexión."
		d["pasos"] = []string{
			"Pulse «Reiniciar» en la sección Sistema (apartado Mantenimiento): es lo que resuelve este fallo.",
			"Revise que el apartado «Detalle de comprobaciones» marca «Resolutor DNS» en rojo.",
			"Este equipo se ve afectado, pero el resto de la red del router no. No es cosa del router.",
		}

	default:
		d["motivo"] = "ok"
		d["titulo"] = "Todo correcto"
		d["detalle"] = "La placa se conecta al router, tiene salida a Internet y emite su red wifi con clientes conectados."
		d["pasos"] = []string{}
	}
	if d["pasos"] == nil {
		d["pasos"] = []string{}
	}
	return d
}

// relojEstado devuelve "ok", "desfasado" o "sin_referencia".
//
// La distincion importa y se vio al probar la averia real: la comparacion
// contra la referencia (una cabecera Date de http://1.1.1.1) necesita Internet.
// Sin uplink no hay referencia, y antes de esto la comprobacion devolvia false:
// la tabla de detalle marcaba "Reloj del sistema: Incorrecto - Sin sincronizar
// (difiere en menos de 1 min)", un aviso que se contradice solo, en plena averia
// y con el reloj perfectamente en hora. El mismo fallo hacia ruido justo en la
// pagina que sirve para Averiguar la averia.
//
// Misma regla del dato no medible que en ap_calidad: no comprobable no es falso.
// "sin_referencia" no es un fallo del reloj, es que no se pudo verificar.
func relojEstado() string {
	a := run("date +%s", 5)
	b := run(`curl -sI --max-time 6 http://1.1.1.1 2>/dev/null | grep -i '^date:' | cut -d' ' -f2- | xargs -I{} date -u -d "{}" +%s`, 12)
	if b == "" {
		return "sin_referencia"
	}
	d := atoi(a) - atoi(b)
	if d > -3600 && d < 3600 {
		return "ok"
	}
	return "desfasado"
}

// ----------------------------------------------------------- mediciones AP

// bitrateMbps convierte "72.2 Mbit/s" al número en Mbit/s; devuelve 0 si el
// texto no es un bitrate reconocible.
func bitrateMbps(s string) float64 {
	f := strings.Fields(s)
	if len(f) < 2 {
		return 0
	}
	v, err := strconv.ParseFloat(f[0], 64)
	if err != nil || v <= 0 {
		return 0
	}
	return v
}

// medicionPing mide la latencia con tres pings al salto de salida a Internet,
// espaciados 200 ms. Devuelve latencia media (ms), jitter (mdev, ms) y
// paquetes perdidos (%). Sin respuesta (sin salida o caída) devuelve (-1,-1,0)
// para que el frontend pinte "—" y no un cero engañoso.
func medicionPing() (avg, jit, perd int) {
	out := run("ping -c3 -i0.2 -W1 8.8.8.8 2>/dev/null", 10)
	if out == "" {
		return -1, -1, 0
	}
	for _, ln := range strings.Split(out, "\n") {
		ln = strings.TrimSpace(ln)
		f := strings.Fields(ln)
		// "3 packets transmitted, 3 received, 0% packet loss, ..."
		for i, w := range f {
			if w == "packet" && i > 0 && strings.HasSuffix(f[i-1], "%") {
				perd = atoi(strings.TrimSuffix(f[i-1], "%"))
			}
		}
		// "rtt min/avg/max/mdev = 12.345/13.0/16.0/0.9 ms"
		if len(f) >= 4 && f[0] == "rtt" {
			vv := strings.Split(strings.TrimSuffix(f[3], ","), "/")
			if len(vv) >= 4 {
				if a, err := strconv.ParseFloat(vv[1], 64); err == nil {
					avg = int(a + 0.5)
				}
				if d, err := strconv.ParseFloat(vv[3], 64); err == nil {
					jit = int(d + 0.5)
				}
				return avg, jit, perd
			}
		}
	}
	return -1, -1, perd
}

// apCalidad arma el objeto de las cuatro fichas de Punto de acceso. Regla del
// dato no medible: null (o lista vacía), nunca un cero, porque "0" se lee como
// "no se está usando nada". El consumo por equipo y por actividad no se mide:
// no hay contador de bytes en la placa y un muestreador de red no distingue
// tráfico. La velocidad es la tasa negociada del enlace al router, no el
// caudal real que atraviesa el repetidor (por eso va también "negociada").
func apCalidad(internet bool, ms, jit, perd int, sub map[string]any, conec int) map[string]any {
	var bajada, subida, neg any = nil, nil, nil
	if v, ok := sub["rx_bitrate"].(string); ok && v != "" {
		if f := bitrateMbps(v); f > 0 {
			bajada = f
		}
	}
	if v, ok := sub["tx_bitrate"].(string); ok && v != "" {
		if f := bitrateMbps(v); f > 0 {
			subida = f
		}
		neg = v
	}
	var rssi any = nil
	if v, ok := sub["senal"].(string); ok && v != "" {
		if f := strings.Fields(v); len(f) > 0 {
			if n, err := strconv.ParseFloat(f[0], 64); err == nil {
				rssi = int(n)
			}
		}
	}
	// hostapd no fija max_num_sta por defecto: su tope es 2007 equipos.
	max := 2007
	if v := leerKV(filepath.Join(confDir, "hostapd.conf"))["max_num_sta"]; v != "" {
		if n := atoi(v); n > 0 {
			max = n
		}
	}
	var porUsu any = nil
	if conec > 0 {
		if b, ok := bajada.(float64); ok {
			porUsu = b / float64(conec)
		}
	}
	var jitV, perdV any = nil, nil
	if internet && jit >= 0 {
		jitV = jit
	}
	if internet {
		perdV = perd
	}
	return map[string]any{
		"consumo": map[string]any{
			"gb_h":         nil,
			"actividad":    []any{},
			"dispositivos": []any{},
		},
		"velocidad": map[string]any{
			"bajada":    bajada,
			"subida":    subida,
			"jitter_ms": jitV,
			"negociada": neg,
		},
		"estabilidad": map[string]any{
			"snr":         nil,
			"rssi":        rssi,
			"jitter_ms":   jitV,
			"perdida_pct": perdV,
		},
		"capacidad": map[string]any{
			"clientes":         conec,
			"max":              max,
			"por_usuario_mbps": porUsu,
			"ctrl":             "airtime fairness",
		},
	}
}

// ---------------------------------------------------------------- modos

var ordenModo = []string{
	"modo", "banda", "ap_ssid_indep", "ap_pass_indep", "ap_subnet",
	"ap_rango_ini", "ap_rango_fin", "ap_ip", "ap_lease",
}

func defaultsModo() map[string]string {
	return map[string]string{
		"modo": "mismo_ssid", "banda": "5g",
		"ap_ssid_indep": "Repeater", "ap_pass_indep": "",
		"ap_subnet": "10.42.0", "ap_rango_ini": "10", "ap_rango_fin": "254",
		"ap_ip": "10.42.0.1", "ap_lease": "12h",
	}
}

func soloDosModos(m map[string]string) {
	for k, v := range defaultsModo() {
		if _, ok := m[k]; !ok {
			m[k] = v
		}
	}
	// El modo puente no se propaga: si alguien lo dejo escrito, se degrada al
	// modo seguro en vez de romper el arranque del servicio.
	if m["modo"] != "ssid_indep" {
		m["modo"] = "mismo_ssid"
	}
	if m["banda"] != "24g" {
		m["banda"] = "5g"
	}
}

func getModo(w http.ResponseWriter, r *http.Request) {
	m := defaultsModo()
	for k, v := range leerKV(modoFile) {
		m[k] = v
	}
	soloDosModos(m)
	ind := leerKV(indFile)
	m["ap_pass_indep"] = ind["pass"]
	modo := map[string]any{
		"modos": []map[string]string{
			{"id": "mismo_ssid", "nombre": "Mismo SSID del router",
				"desc": "El punto de acceso repite el nombre y la clave del router. Los dispositivos eligen automáticamente la señal más fuerte y no es necesario cambiar de red. Cada equipo recibe una IP propia (10.42.0.x) y sale a Internet por el repetidor."},
			{"id": "ssid_indep", "nombre": "Red independiente",
				"desc": "El repetidor tiene nombre y clave de red propios. Sirve para separar el tráfico de la red principal o para equipos antiguos; hay que seleccionar esta red explícitamente."},
		},
		"bandas": []map[string]string{
			{"id": "5g", "nombre": "5 GHz", "desc": "Más velocidad, menos alcance. Indicado cuando el punto de acceso está cerca de la placa."},
			{"id": "24g", "nombre": "2.4 GHz", "desc": "Más alcance, menos velocidad. Indicado para cubrir otra habitación o el exterior."},
		},
		"aviso_puente": "El modo puente no existe en esta placa: los tres drivers wifi (rt2800usb, Unisoc y rtl8192eu) responden «Device does not allow enslaving to a bridge», y un punto de acceso que repite el SSID del router sin un puente real corta la conexión de quien se conecte. Por eso está descartado por seguridad; los modos disponibles son «Mismo SSID» y «Red independiente».",
		"modo":         m["modo"],
		"banda":        m["banda"],
		"ssid_indep":   m["ap_ssid_indep"],
		"pass_indep":   m["ap_pass_indep"],
		"subnet":       m["ap_subnet"] + ".0/24",
		"rango_dhcp":   m["ap_subnet"] + "." + m["ap_rango_ini"] + " - " + m["ap_subnet"] + "." + m["ap_rango_fin"],
		"lease":        m["ap_lease"],
		"ip_ap":        m["ap_ip"],
	}
	jsonResp(w, modo)
}

func postModo(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Modo  string `json:"modo"`
		Banda string `json:"banda"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		errResp(w, "peticion invalida", 400)
		return
	}
	in.Modo = strings.TrimSpace(in.Modo)
	in.Banda = strings.TrimSpace(in.Banda)

	switch in.Modo {
	case "mismo_ssid", "ssid_indep":
	case "misma_ip", "bridge", "puente", "":
		errResp(w, "El modo puente no existe en esta placa: los drivers wifi no permiten enlistarse a un puente. Los modos disponibles son «Mismo SSID» y «Red independiente».", 400)
		return
	default:
		errResp(w, "modo desconocido: "+in.Modo, 400)
		return
	}
	if in.Banda != "5g" && in.Banda != "24g" {
		errResp(w, "banda desconocida: "+in.Banda+" (use 5g o 24g)", 400)
		return
	}

	prevBytes, err := os.ReadFile(modoFile)
	if err != nil {
		errResp(w, "no se puede leer modo.conf: "+err.Error(), 500)
		return
	}
	m := leerKV(modoFile)
	prevModo, prevBanda := m["modo"], m["banda"]
	if prevModo == in.Modo && prevBanda == in.Banda {
		jsonResp(w, map[string]any{"status": "sin_cambios", "modo": in.Modo, "banda": in.Banda})
		return
	}
	m["modo"] = in.Modo
	m["banda"] = in.Banda
	soloDosModos(m)
	if err := escribirKV(modoFile, m, ordenModo); err != nil {
		errResp(w, "no se puede escribir modo.conf: "+err.Error(), 500)
		return
	}

	jsonResp(w, map[string]any{
		"status": "aplicando", "modo": in.Modo, "banda": in.Banda,
		"anterior": map[string]string{"modo": prevModo, "banda": prevBanda},
		"nota":     "La red se corta unos segundos mientras se reconfigura. Esta página permanecerá disponible.",
	})

	go func() {
		run("systemctl restart "+servicio, 180)
		esperarSano(120)
		if !sano() {
			_ = os.WriteFile(modoFile, prevBytes, 0644)
			log.Printf("cambio de modo a %s/%s dejo la red caida: se revierte a %s/%s", in.Modo, in.Banda, prevModo, prevBanda)
			run("systemctl restart "+servicio, 180)
		}
	}()
}

func sano() bool {
	return runOK("systemctl is-active --quiet "+servicio, 10) &&
		runOK(fmt.Sprintf("iw dev %s link 2>/dev/null | grep -q 'Connected to'", ifSubida), 10) &&
		runOK("ping -c1 -W4 8.8.8.8 >/dev/null 2>&1", 10) &&
		runOK("pgrep -f 'hostapd .*hostapd.conf' >/dev/null", 8)
}

func esperarSano(segundos int) bool {
	for i := 0; i < segundos/5; i++ {
		time.Sleep(5 * time.Second)
		if sano() {
			return true
		}
	}
	return false
}

func postIndep(w http.ResponseWriter, r *http.Request) {
	var in struct {
		SSID string `json:"ssid"`
		Pass string `json:"pass"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		errResp(w, "peticion invalida", 400)
		return
	}
	in.SSID = strings.TrimSpace(in.SSID)
	if n := len(in.SSID); n < 1 || n > 32 {
		errResp(w, "el nombre de red debe tener entre 1 y 32 caracteres", 400)
		return
	}
	if strings.ContainsAny(in.SSID, "\"\\\n\r\t") {
		errResp(w, "el nombre de red tiene caracteres no permitidos", 400)
		return
	}
	if l := len(in.Pass); l < 8 || l > 63 {
		errResp(w, "la clave debe tener entre 8 y 63 caracteres", 400)
		return
	}
	if strings.ContainsAny(in.Pass, "\"\\\n\r\t") {
		errResp(w, "la clave tiene caracteres no permitidos", 400)
		return
	}
	ind := leerKV(indFile)
	if ind["ssid"] == in.SSID && ind["pass"] == in.Pass {
		jsonResp(w, map[string]any{"status": "sin_cambios"})
		return
	}
	ind["ssid"] = in.SSID
	ind["pass"] = in.Pass
	if err := escribirKV(indFile, ind, []string{"ssid", "pass"}); err != nil {
		errResp(w, "no se puede guardar: "+err.Error(), 500)
		return
	}
	m := leerKV(modoFile)
	m["ap_ssid_indep"] = in.SSID
	m["ap_pass_indep"] = in.Pass
	soloDosModos(m)
	_ = escribirKV(modoFile, m, ordenModo)
	jsonResp(w, map[string]any{"status": "guardado", "aplicar": "hace falta aplicar los cambios para que el AP lo tome"})
}

// -------------------------------------------------------------- terminal

type comando struct {
	ID     string `json:"id"`
	Grupo  string `json:"grupo"`
	Nombre string `json:"nombre"`
	Desc   string `json:"desc"`
	Cmd    string `json:"-"`
}

var catalogo = []comando{
	// --- interfaz yAssociation
	{ID: "iw_dev", Grupo: "Interfaz wifi", Nombre: "Ver las interfaces",
		Desc: "Lista las placas wifi y su modo.", Cmd: "iw dev"},
	{ID: "subida_link", Grupo: "Interfaz wifi", Nombre: "Detalle de la subida",
		Desc: "A qué router está unida, con qué señal, canal y velocidad.", Cmd: "iw dev " + ifSubida + " link"},
	{ID: "subida_info", Grupo: "Interfaz wifi", Nombre: "Modo de la placa de subida",
		Desc: "Datos de la interfaz que se asocia al router.", Cmd: "iw dev " + ifSubida + " info"},
	{ID: "ap_info", Grupo: "Interfaz wifi", Nombre: "Modo del punto de acceso",
		Desc: "Datos de la interfaz que emite la red.", Cmd: "iw dev " + ifAP + " info"},
	{ID: "ap_scan", Grupo: "Interfaz wifi", Nombre: "Escanear redes",
		Desc: "Qué redes se ven desde la placa y con qué señal.", Cmd: "iw dev " + ifAP + " scan | grep -E '^BSSID|SSID:|signal:|freq:'"},
	{ID: "reg", Grupo: "Interfaz wifi", Nombre: "Dominio regulatorio",
		Desc: "El límite legal de potencia y canales por país.", Cmd: "iw reg get"},
	{ID: "cap", Grupo: "Interfaz wifi", Nombre: "Capacidades de la placa",
		Desc: "Bandas y canales que soporta el hardware.", Cmd: "iw list | head -40"},
	{ID: "respaldo_info", Grupo: "Interfaz wifi", Nombre: "Placa wifi de respaldo",
		Desc: "Estado del segundo dongle USB.", Cmd: "iw dev " + ifRespaldo + " info 2>&1 | head -6"},

	// --- red
	{ID: "link", Grupo: "Red", Nombre: "Interfaces de red",
		Desc: "Estado arriba/abajo de cada interfaz.", Cmd: "ip -br link"},
	{ID: "addr", Grupo: "Red", Nombre: "Direcciones IP",
		Desc: "Qué IP tiene cada interfaz.", Cmd: "ip -br -4 addr"},
	{ID: "ruta", Grupo: "Red", Nombre: "Tabla de rutas",
		Desc: "A dónde sale cada tráfico.", Cmd: "ip route"},
	{ID: "dns", Grupo: "Red", Nombre: "Resolutor de nombres",
		Desc: "Qué servidores DNS están configurados.", Cmd: "cat /etc/resolv.conf"},
	{ID: "sockets", Grupo: "Red", Nombre: "Conexiones abiertas",
		Desc: "Qué procesos tienen puertos abiertos.", Cmd: "ss -tunap | head -30"},
	{ID: "nat", Grupo: "Red", Nombre: "Reglas de NAT",
		Desc: "Las reglas que comparten la salida a internet.", Cmd: "iptables -t nat -L POSTROUTING -n -v"},
	{ID: "forward", Grupo: "Red", Nombre: "Reglas de reenvío",
		Desc: "Qué tráfico se permite pasar del AP al router.", Cmd: "iptables -L FORWARD -n -v"},
	{ID: "ping_google", Grupo: "Red", Nombre: "Prueba a Internet (8.8.8.8)",
		Desc: "Mide si hay salida a internet y cuánto tarda.", Cmd: "ping -c 4 -W 3 8.8.8.8"},
	{ID: "ping_cloud", Grupo: "Red", Nombre: "Prueba a Internet (1.1.1.1)",
		Desc: "Igual, pero contra otro servidor, por si uno filtra.", Cmd: "ping -c 4 -W 3 1.1.1.1"},
	{ID: "traceroute", Grupo: "Red", Nombre: "Ruta hacia Internet",
		Desc: "Por qué/what saltos da hasta el destino.", Cmd: "traceroute -n -w 1 -q 1 -m 8 8.8.8.8 2>&1 | head -12"},
	{ID: "dns_test", Grupo: "Red", Nombre: "Resolver un nombre",
		Desc: "Comprueba si el DNS responde.", Cmd: "getent hosts github.com; getent hosts one.one.one.one"},

	// --- servicio
	{ID: "svc_rep", Grupo: "Servicio", Nombre: "Estado del repetidor",
		Desc: "Si el servicio está activo y qué hizo en el último arranque.", Cmd: "systemctl status " + servicio + " --no-pager -l | head -25"},
	{ID: "svc_web", Grupo: "Servicio", Nombre: "Estado de esta web",
		Desc: "Estado del backend que estás viendo.", Cmd: "systemctl status orangepi-webui --no-pager -l | head -20"},
	{ID: "log_rep", Grupo: "Servicio", Nombre: "Registro del punto de acceso",
		Desc: "Últimas decisiones del script que levanta el AP.", Cmd: "tail -n 50 " + logRepetor},
	{ID: "log_wifi", Grupo: "Servicio", Nombre: "Registro de la asociación",
		Desc: "Con qué red se asoció la placa de subida.", Cmd: "tail -n 30 /var/log/conectar-wifi.log"},
	{ID: "journal", Grupo: "Servicio", Nombre: "Registro del sistema",
		Desc: "Mensajes del servicio con detalle.", Cmd: "journalctl -u " + servicio + " -n 40 --no-pager"},
	{ID: "leases", Grupo: "Servicio", Nombre: "Clientes que pidieron IP",
		Desc: "Direcciones entregadas por el DHCP del AP.", Cmd: "cat /var/lib/misc/dnsmasq.leases"},
	{ID: "estaciones", Grupo: "Servicio", Nombre: "Estadísticas de los conectados",
		Desc: "Tráfico y tiempo de cada equipo asociado.", Cmd: "iw dev " + ifAP + " station dump"},

	// --- hardware
	{ID: "lsusb", Grupo: "Hardware", Nombre: "Dispositivos USB",
		Desc: "Módems, dongles y hubs conectados.", Cmd: "lsusb"},
	{ID: "lsmod_wifi", Grupo: "Hardware", Nombre: "Módulos wifi cargados",
		Desc: "Qué driver maneja cada placa wifi.", Cmd: "lsmod | grep -E 'rt2|rtl8|cfg80211|mac80211|8189|8873|unisoc'"},
	{ID: "mem", Grupo: "Hardware", Nombre: "Memoria",
		Desc: "Cuánta RAM se está usando.", Cmd: "free -h"},
	{ID: "disco", Grupo: "Hardware", Nombre: "Disco",
		Desc: "Espacio usado en la microSD.", Cmd: "df -h /"},
	{ID: "temp", Grupo: "Hardware", Nombre: "Temperatura",
		Desc: "Temperatura de la placa; si pasa de 80 °C hay que ventilar.", Cmd: "v=$(cat /sys/class/thermal/thermal_zone0/temp 2>/dev/null); [ -n \"$v\" ] && echo \"$((v/1000)) °C\" || echo 'sin sensor'"},
	{ID: "uptime", Grupo: "Hardware", Nombre: "Tiempo encendido",
		Desc: "Cuánto lleva la placa funcionando y cuánta carga tiene.", Cmd: "uptime"},
	{ID: "dmesg", Grupo: "Hardware", Nombre: "Mensajes del kernel",
		Desc: "Errores recientes del sistema.", Cmd: "dmesg | tail -n 30"},
}

var porID = func() map[string]comando {
	m := map[string]comando{}
	for _, c := range catalogo {
		m[c.ID] = c
	}
	return m
}()

func getComandos(w http.ResponseWriter, r *http.Request) {
	grupos := map[string][]comando{}
	for _, c := range catalogo {
		cp := c
		grupos[c.Grupo] = append(grupos[c.Grupo], cp)
	}
	var nombres []string
	for g := range grupos {
		nombres = append(nombres, g)
	}
	sort.Strings(nombres)
	salida := make([]map[string]any, 0, len(nombres))
	for _, g := range nombres {
		salida = append(salida, map[string]any{"grupo": g, "comandos": grupos[g]})
	}
	jsonResp(w, map[string]any{"grupos": salida, "total": len(catalogo)})
}

func postComando(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		errResp(w, "peticion invalida", 400)
		return
	}
	c, ok := porID[strings.TrimSpace(in.ID)]
	if !ok {
		errResp(w, "ese comando no está en la lista", 400)
		return
	}
	inicio := time.Now()
	salida := run(c.Cmd, 45)
	if len(salida) > maxSalida {
		salida = salida[:maxSalida] + "\n\n… (salida recortada)"
	}
	jsonResp(w, map[string]any{
		"id": c.ID, "nombre": c.Nombre, "cmd": c.Cmd,
		"salida": salida, "ms": time.Since(inicio).Milliseconds(),
	})
}

// ------------------------------------------------------------------ varios

func getLogs(w http.ResponseWriter, r *http.Request) {
	n := atoi(r.URL.Query().Get("n"))
	if n <= 0 || n > 400 {
		n = 120
	}
	rep := run(fmt.Sprintf("tail -n %d %s", n, logRepetor), 10)
	wifi := run("tail -n 30 /var/log/conectar-wifi.log", 8)
	partes := []string{}
	if rep != "" {
		partes = append(partes, "== punto de acceso ==", rep)
	}
	if wifi != "" {
		partes = append(partes, "== asociación al router ==", wifi)
	}
	jsonResp(w, map[string]any{"log": strings.Join(partes, "\n\n")})
}

func getHardware(w http.ResponseWriter, r *http.Request) {
	tipo := r.URL.Query().Get("tipo")
	if tipo == "iw" {
		jsonResp(w, map[string]any{"datos": run("iw dev", 8)})
		return
	}
	jsonResp(w, map[string]any{"usb": run("lsusb", 10), "modulos": run("lsmod | sort", 10)})
}

// ------------------------------------------------------------ redes del router
//
// El formato de redes.conf lo fija conectar-wifi.sh: una red por linea, campos
// separados por "|" -> SSID|CLAVE|BSSID. El BSSID es opcional, el SSID y la clave
// pueden venir entre comillas dobles porque el parser las quita.
//
// Importante: la clave viaja desde el navegador hasta wpa_supplicant, y ahi se
// escribe como psk="CLAVE" dentro de un fichero de texto plano. Si la clave
// trajera una comilla, una barra invertida o un salto de linea cerraria la
// comilla o inyectaria un bloque network= falso. Por eso valida antes de
// escribir, no despues: una red mal guardada deja la placa sin subida y es
// justo el fallo que estas pantallas existen para evitar.

type redRouter struct {
	SSID  string
	Clave string
	BSSID string
	Linea int // numero de linea en el archivo, -1 si no estaba
}

func leerRedes() []redRouter {
	var l []redRouter
	for i, ln := range strings.Split(run("cat "+redesFile, 8), "\n") {
		ln = strings.TrimSpace(ln)
		if ln == "" || strings.HasPrefix(ln, "#") {
			continue
		}
		f := strings.SplitN(ln, "|", 3)
		if len(f) < 2 {
			continue
		}
		limpia := func(s string) string { return strings.Trim(strings.TrimSpace(s), "\"") }
		r := redRouter{SSID: limpia(f[0]), Clave: limpia(f[1]), Linea: i}
		if len(f) > 2 {
			r.BSSID = limpia(f[2])
		}
		l = append(l, r)
	}
	return l
}

// guardarRedes escribe el archivo completo. Antes deja una copia .bak-<sello>
// y conserva solo las 5 mas recientes: guardar sin red de vuelta es peor que no
// guardar, y un archivo que se regenera entero necesita poder deshacerse entero.
func guardarRedes(l []redRouter) error {
	dir := filepath.Dir(redesFile)
	_ = os.MkdirAll(dir, 0755)
	if _, err := os.Stat(redesFile); err == nil {
		sello := time.Now().Format("20060102-150405")
		if b, err := os.ReadFile(redesFile); err == nil {
			_ = os.WriteFile(redesFile+".bak-"+sello, b, 0600)
		}
		limpiarBackups(dir, "redes.conf.bak-", 5)
	}

	var sb strings.Builder
	sb.WriteString("# Redes del router a las que puede asociarse la placa.\n")
	sb.WriteString("# Formato: SSID|CLAVE|BSSID   (BSSID opcional)\n")
	sb.WriteString("# Gestionado desde la web. Editar a mano se pierde en el proximo guardado.\n")
	sb.WriteString("# El BSSID ancla la asociacion: en modo «Mismo SSID» evita que la\n")
	sb.WriteString("# placa se conecte a su propio punto de acceso.\n")
	for _, r := range l {
		sb.WriteString(r.SSID + "|" + r.Clave)
		if r.BSSID != "" {
			sb.WriteString("|" + r.BSSID)
		}
		sb.WriteString("\n")
	}

	tmp := redesFile + ".tmp"
	// 0600 a proposito: el archivo contiene en claro la clave de cada red y solo
	// root lo necesita (lo lee conectar-wifi.sh desde el servicio).
	if err := os.WriteFile(tmp, []byte(sb.String()), 0600); err != nil {
		return err
	}
	if err := os.Rename(tmp, redesFile); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func limpiarBackups(dir, prefijo string, max int) {
	ds, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var baks []string
	for _, d := range ds {
		if !d.IsDir() && strings.HasPrefix(d.Name(), prefijo) {
			baks = append(baks, d.Name())
		}
	}
	// ReadDir ordena por nombre, y el sello es cronologico, asi que el ultimo
	// es el mas nuevo.
	if len(baks) <= max {
		return
	}
	for _, b := range baks[:len(baks)-max] {
		_ = os.Remove(filepath.Join(dir, b))
	}
}

// validaRed devuelve el motivo por el que una red no se puede guardar, o "" si
// esta bien. Separa el SSID de la clave porque los dos Limits son distintos (32
// y 63) y confundirlos daba el error equivocado.
func validaRed(ssid, clave, bssid string) string {
	if n := len(ssid); n < 1 || n > 32 {
		return "el nombre de la red debe tener entre 1 y 32 caracteres"
	}
	if strings.ContainsAny(ssid, "\"\\\n\r\t|") {
		return "el nombre de la red no puede contener comillas, barras invertidas ni el símbolo |"
	}
	if l := len(clave); l < 8 || l > 63 {
		return "la clave debe tener entre 8 y 63 caracteres"
	}
	if strings.ContainsAny(clave, "\"\\\n\r\t") {
		return "la clave no puede contener comillas, barras invertidas ni saltos de línea"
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

// getRedes lista las redes guardadas. La clave NUNCA se devuelve: la version
// anterior de esta web (julio, en ~/Descargas/Repetidor) si la devolvia en
// claro y sin autenticacion. Se marca cual esta en uso comparando el SSID
// guardado con el que el kernel dice tener asociado, que es la unica fuente
// que no miente.
func getRedes(w http.ResponseWriter, r *http.Request) {
	activa := runOK("iw dev "+ifSubida+" link 2>/dev/null | grep -q '^Connected to'", 8)
	ssidActivo := ""
	if activa {
		ssidActivo = run("iw dev "+ifSubida+" link 2>/dev/null | awk -F': ' '/SSID:/{print $2}'", 8)
		ssidActivo = strings.TrimSpace(ssidActivo)
	}
	rs := leerRedes()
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
	jsonResp(w, l)
}

// postRedes agrega una red, o reemplaza la clave si el SSID ya estaba. Así
// corregir una clave no obliga a borrarla antes, que es el rodeo que hacia
// falta con el borrar-y-volver-a-poner de la version de julio.
func postRedes(w http.ResponseWriter, r *http.Request) {
	var in struct {
		SSID  string `json:"ssid"`
		Clave string `json:"clave"`
		BSSID string `json:"bssid"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&in); err != nil {
		errResp(w, "petición inválida", 400)
		return
	}
	in.SSID = strings.TrimSpace(in.SSID)
	in.Clave = strings.TrimSpace(in.Clave)
	in.BSSID = strings.ToLower(strings.TrimSpace(in.BSSID))

	if msg := validaRed(in.SSID, in.Clave, in.BSSID); msg != "" {
		errResp(w, msg, 400)
		return
	}

	l := leerRedes()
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
		l = append(l, redRouter{SSID: in.SSID, Clave: in.Clave, BSSID: in.BSSID})
	}

	if err := guardarRedes(l); err != nil {
		errResp(w, "no se puede guardar la red: "+err.Error(), 500)
		return
	}

	jsonResp(w, map[string]any{
		"status": "aplicando",
		"accion": accion,
		"ssid":   in.SSID,
		"indice": existente,
		"nota": "Se reintenta la asociación con el router. La salida a Internet se corta " +
			"unos segundos y vuelve sola; la red del punto de acceso no se cae.",
	})

	// Reasociar aqui y no reiniciar el servicio entero: conectar-wifi.sh solo
	// toca la interfaz de subida y su wpa_supplicant, nunca wlan0 ni hostapd, asi
	// que el AP y esta pagina siguen disponibles mientras busca el router. Es el
	// mismo criterio que sostiene el resto del arranque en niveles.
	go func() {
		run("systemctl restart "+servicio, 180)
	}()
}

// delRedes borra una red por indice. Por indice y no por SSID porque el archivo
// admite lineas repetidas y borrar «todas las que se llamen asi» seria un
// sorpresa; con el indice el botón borra exactamente la fila que se pulsó.
func delRedes(w http.ResponseWriter, r *http.Request) {
	// Atoi y no Sscanf: Sscanf("%d") acepta "2x" como 2 y "1.5" como 1, asi que
	// "?indice=2x" borraria una red distinta de la que pedia quien pulsó.
	idx, err := strconv.Atoi(r.URL.Query().Get("indice"))
	if err != nil || idx < 0 {
		errResp(w, "hace falta un índice de red válido", 400)
		return
	}
	l := leerRedes()
	if idx >= len(l) {
		errResp(w, "esa red ya no existe", 404)
		return
	}
	ssid := l[idx].SSID
	l = append(l[:idx:idx], l[idx+1:]...)
	if err := guardarRedes(l); err != nil {
		errResp(w, "no se puede guardar: "+err.Error(), 500)
		return
	}
	jsonResp(w, map[string]any{
		"status": "aplicando", "accion": "eliminada", "ssid": ssid,
		"nota": "Se reintenta la asociación con el router. La salida a Internet se corta " +
			"unos segundos y vuelve sola; la red del punto de acceso no se cae.",
	})
	go func() {
		run("systemctl restart "+servicio, 180)
	}()
}

// getEscanea lista las redes que la placa ve a la vista, para elegir SSID y BSSID
// sin escribirlos a mano. Es una ayuda, no un requisito: si falla se devuelve
// el motivo y el formulario sigue sirviendo. Escanea desde la interfaz de
// subida, que es la unica en modo estación, y puede dar un parpadeo en la
// conexión mientras dura.
func getEscanea(w http.ResponseWriter, r *http.Request) {
	sal := run("iw dev "+ifSubida+" scan 2>/dev/null | grep -E '^BSS|^\\s+(SSID|signal|freq):'", 20)
	if strings.TrimSpace(sal) == "" {
		errResp(w, "no se pudo escanear. Puede que la placa esté reasociando en este "+
			"momento, o que la interfaz esté ocupada. Vuelva a intentarlo en unos "+
			"segundos o escriba el nombre a mano.", 503)
		return
	}
	type vista struct {
		BSSID string
		SSID  string
		Senal string
		Freq  string
		Canal string
		DBm   int
	}
	var out []vista
	var v vista
	volcar := func() {
		if v.BSSID == "" || v.SSID == "" {
			return
		}
		// signal viene como "-35.00 dBm" -> -35
		v.Senal = strings.TrimSpace(strings.Replace(v.Senal, "dBm", "", 1))
		if f, err := strconv.ParseFloat(v.Senal, 64); err == nil {
			v.DBm = int(f)
		} else if i, err := strconv.Atoi(v.Senal); err == nil {
			v.DBm = i
		}
		v.Freq = strings.TrimSpace(v.Freq)
		// El canal se saca de la frecuencia: 2412 -> 1, 2437 -> 6, 2462 -> 11
		// en 2.4 GHz, y en 5 GHz 5180 -> 36, incrementando de 5 en 5.
		if hz, err := strconv.Atoi(v.Freq); err == nil {
			if hz >= 2412 && hz <= 2472 {
				v.Canal = strconv.Itoa((hz - 2407) / 5)
			} else if hz > 5000 {
				v.Canal = strconv.Itoa((hz - 5000) / 5)
			}
		}
		out = append(out, v)
		v = vista{}
	}
	for _, ln := range strings.Split(sal, "\n") {
		t := strings.TrimSpace(ln)
		switch {
		case strings.HasPrefix(t, "BSS "):
			volcar()
			// Formato: "BSS 38:4c:90:d3:72:f0(on wlx...) -- associated"
			rest := strings.TrimPrefix(t, "BSS ")
			if p := strings.Index(rest, "("); p > 0 {
				v.BSSID = strings.ToLower(strings.TrimSpace(rest[:p]))
			} else {
				v.BSSID = strings.ToLower(strings.Fields(rest)[0])
			}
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
		out = []vista{}
	}
	// La red en uso primero, y el resto de mas senal a menos: es el orden en el
	// que una persona elegiria. La senal se compara en numero, no como texto:
	// "-55" y "-9" ordenados como cadena dan "-55" primero, que es el mas flojo.
	actual := bssidActual()
	sort.SliceStable(out, func(a, b int) bool {
		if out[a].BSSID == actual {
			return true
		}
		if out[b].BSSID == actual {
			return false
		}
		return out[a].DBm > out[b].DBm // mas dBm es mas negativo, o sea peor
	})
	jsonResp(w, out)
}

// bssidActual es el BSSID al que la placa esta asociada ahora mismo. Reutiliza
// infoIf porque esta version de iw no imprime una linea "BSSID:": el BSSID va
// dentro de "Connected to 38:4c:90:d3:72:f0 (on wlx...)". Usar un awk propio
// buscando "BSSID:" habria devuelto vacio siempre y la ordenacion del escaneo
// habria puesto la red en uso donde tocara.
func bssidActual() string {
	return strings.ToLower(strings.TrimSpace(infoIf(ifSubida)["bssid"].(string)))
}

func postReiniciar(w http.ResponseWriter, r *http.Request) {
	que := r.URL.Query().Get("que")
	if que == "placa" {
		jsonResp(w, map[string]any{"status": "reiniciando", "nota": "La placa se apaga y vuelve a encenderse sola en unos 40 segundos."})
		go func() {
			time.Sleep(2 * time.Second)
			_ = exec.Command("/sbin/shutdown", "-r", "now").Run()
		}()
		return
	}
	jsonResp(w, map[string]any{"status": "reiniciando", "servicio": servicio})
	go func() { run("systemctl restart "+servicio, 180) }()
}

func getIndex(w http.ResponseWriter, r *http.Request) {
	p := filepath.Join(baseDir, "webui", "frontend", "index.html")
	b, err := os.ReadFile(p)
	if err != nil {
		http.Error(w, "falta index.html", 500)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(b)
}

func postLogin(w http.ResponseWriter, r *http.Request) {
	ip := r.RemoteAddr
	if i := strings.LastIndex(ip, ":"); i > 0 {
		ip = ip[:i]
	}
	if ok, espera := lim.permite(ip); !ok {
		errResp(w, fmt.Sprintf("demasiados intentos. Probá en %d segundos", espera), 429)
		return
	}
	var in struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&in); err != nil {
		errResp(w, "peticion invalida", 400)
		return
	}
	if !claveCorrecta(in.Password) {
		log.Printf("clave incorrecta desde %s", ip)
		errResp(w, "clave incorrecta", 401)
		return
	}
	lim.exito(ip)
	tok := ses.crear()
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: tok, Path: "/",
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
		MaxAge: int(sesionTTL.Seconds()),
	})
	jsonResp(w, map[string]any{"status": "ok"})
}

func postLogout(w http.ResponseWriter, r *http.Request) {
	ses.borrar(sesionDe(r))
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1})
	jsonResp(w, map[string]any{"status": "ok"})
}

func getSession(w http.ResponseWriter, r *http.Request) {
	ok := ses.valido(sesionDe(r))
	jsonResp(w, map[string]any{"autenticado": ok})
}

// -------------------------------------------------------------------- main

func main() {
	if err := cargarHash(); err != nil {
		log.Fatalf("no puedo arrancar sin clave de acceso: %v", err)
	}

	go func() {
		for {
			time.Sleep(10 * time.Minute)
			ses.limpiar()
		}
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		getIndex(w, r)
	})
	// Static files for frontend modules (JS, CSS)
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(baseDir+"/webui/frontend"))))
	mux.HandleFunc("/api/login", postLogin)
	mux.HandleFunc("/api/logout", postLogout)
	mux.HandleFunc("/api/session", getSession)
	mux.HandleFunc("/api/status", requiereAuth(getStatus))
	mux.HandleFunc("/api/modo", requiereAuth(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			getModo(w, r)
		case http.MethodPost:
			postModo(w, r)
		default:
			errResp(w, "metodo no permitido", 405)
		}
	}))
	mux.HandleFunc("/api/modo-indep", requiereAuth(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			getModo(w, r)
		case http.MethodPost:
			postIndep(w, r)
		default:
			errResp(w, "metodo no permitido", 405)
		}
	}))
	mux.HandleFunc("/api/comandos", requiereAuth(getComandos))
	mux.HandleFunc("/api/comando", requiereAuth(postComando))
	mux.HandleFunc("/api/logs", requiereAuth(getLogs))
	mux.HandleFunc("/api/hardware", requiereAuth(getHardware))
	mux.HandleFunc("/api/redes", requiereAuth(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			postRedes(w, r)
		default:
			getRedes(w, r)
		}
	}))
	mux.HandleFunc("/api/redes/borrar", requiereAuth(delRedes))
	mux.HandleFunc("/api/escanear", requiereAuth(getEscanea))
	mux.HandleFunc("/api/reiniciar", requiereAuth(postReiniciar))

	srv := &http.Server{
		Addr:              puerto,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      90 * time.Second,
	}
	log.Printf("web escuchando en %s (2 modos: mismo_ssid y ssid_indep; el modo puente no existe)", puerto)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func getStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		errResp(w, "metodo no permitido", 405)
		return
	}
	jsonResp(w, estado())
}

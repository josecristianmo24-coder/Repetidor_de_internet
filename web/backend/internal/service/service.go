package service

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"repetidor/internal/config"
)

const (
	Servicio   = "orangepi-repeter"
	LogRepetor = "/var/log/repetidor.log"
	MaxSalida  = 24000
)

// coalescer funde reinicios concurrentes del servicio oneshot: si llega otro
// pedido en pleno reinicio, se recoge como pendiente y se corre uno extra al
// terminar, sin pisarse (M2). Logica separada para poder testearla (R-03).
type coalescer struct {
	mu      sync.Mutex
	activo  bool
	pendien bool
}

// pide registra un reinicio: true = a este llamador le toca correr el
// systemctl restart; false = ya hay uno en curso y el pedido queda anotado.
func (c *coalescer) pide() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.activo {
		c.pendien = true
		return false
	}
	c.activo = true
	return true
}

// fin marca el fin del trabajo en curso: true = habia un pedido anotado y
// hay que correr otro reinicio mas.
func (c *coalescer) fin() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.pendien {
		c.activo = false
		return false
	}
	c.pendien = false
	return true
}

var reinicio coalescer

// ReiniciarRepeter reinicia orangepi-repeter de forma asincrona y coalescida.
func ReiniciarRepeter() {
	if !reinicio.pide() {
		return
	}
	go func() {
		for {
			Run("systemctl restart "+Servicio, 180)
			if !reinicio.fin() {
				return
			}
			fmt.Printf("[%s] reinicio coalescido: otro guardado llego en pleno reinicio\n", time.Now().Format("2006-01-02 15:04:05"))
		}
	}()
}

// run ejecuta un comando con timeout y devuelve la salida
func Run(cmd string, secs int) string {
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

// RunOK devuelve true si el comando terminó bien
func RunOK(cmd string, secs int) bool {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(secs)*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "/bin/sh", "-c", cmd).Run() == nil
}

func Atoi(s string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}

// FreqACanal convierte frecuencia MHz a canal WiFi
func FreqACanal(freq int) int {
	switch {
	case freq >= 2400 && freq <= 2500:
		return (freq - 2407) / 5
	case freq >= 4900 && freq <= 5900:
		return (freq - 5000) / 5
	}
	return 0
}

// InfoIf obtiene información de una interfaz
func InfoIf(iface string) map[string]any {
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

	if ip := Run(fmt.Sprintf("ip -4 addr show dev %s 2>/dev/null | awk '/inet /{print $2}'", iface), 6); ip != "" {
		m["ip"] = ip
		if p := strings.SplitN(ip, "/", 2); len(p) == 2 {
			m["subnet"] = p[1]
		}
	}
	if mac := Run(fmt.Sprintf("cat /sys/class/net/%s/address 2>/dev/null", iface), 5); mac != "" {
		m["mac"] = mac
	}
	if RunOK(fmt.Sprintf("ip link show dev %s 2>/dev/null | grep -q 'state UP'", iface), 6) {
		m["estado"] = "arriba"
	}

	link := Run(fmt.Sprintf("iw dev %s link 2>/dev/null", iface), 8)
	if strings.Contains(link, "Not connected") || link == "" {
		if RunOK(fmt.Sprintf("iw dev %s info 2>/dev/null | grep -q 'type AP'", iface), 6) {
			m["modo_wifi"] = "AP"
		} else if RunOK(fmt.Sprintf("iw dev %s info 2>/dev/null | grep -q 'type managed'", iface), 6) {
			m["modo_wifi"] = "estacion"
		}
		return m
	}
	if RunOK(fmt.Sprintf("iw dev %s info 2>/dev/null | grep -q 'type AP'", iface), 6) {
		m["modo_wifi"] = "AP"
	} else {
		m["modo_wifi"] = "estacion"
	}

	if b := Run(fmt.Sprintf("iw dev %s link 2>/dev/null | sed -n 's/^Connected to \\([0-9a-f:]\\{17\\}\\).*/\\1/p'", iface), 8); b != "" {
		m["bssid"] = b
	}
	for _, l := range strings.Split(Run(fmt.Sprintf("iw dev %s link 2>/dev/null", iface), 8), "\n") {
		l = strings.TrimSpace(l)
		switch {
		case strings.HasPrefix(l, "SSID:"):
			m["ssid"] = strings.TrimSpace(strings.TrimPrefix(l, "SSID:"))
		case strings.HasPrefix(l, "signal:"):
			m["senal"] = strings.TrimSpace(strings.TrimPrefix(l, "signal:"))
		case strings.HasPrefix(l, "freq:"):
			f := strings.TrimSpace(strings.TrimPrefix(l, "freq:"))
			m["frecuencia"] = f
			if c := FreqACanal(atoi(strings.Fields(f + " ")[0])); c > 0 {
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

// InfoEthernet lee el puerto cableado end0 sin depender de iw: carrier,
// operstate e IPv4. carrier puede no leerse si la interfaz esta abajo.
func InfoEthernet() map[string]any {
	m := map[string]any{"interfaz": config.IfEthernet, "carrier": false, "operstate": "", "ip": ""}
	if b, err := os.ReadFile("/sys/class/net/" + config.IfEthernet + "/carrier"); err == nil {
		m["carrier"] = strings.TrimSpace(string(b)) == "1"
	}
	if b, err := os.ReadFile("/sys/class/net/" + config.IfEthernet + "/operstate"); err == nil {
		m["operstate"] = strings.TrimSpace(string(b))
	}
	if ip := Run(fmt.Sprintf("ip -4 addr show dev %s 2>/dev/null | awk '/inet /{print $2; exit}'", config.IfEthernet), 6); ip != "" {
		m["ip"] = ip
	}
	return m
}

// AdaptadoresUSB enumera los dongles wlx* presentes. El AIC tarda en
// enumerar al arrancar, asi que la lista puede venir vacia.
func AdaptadoresUSB() []map[string]any {
	out := []map[string]any{}
	ents, err := os.ReadDir("/sys/class/net")
	if err != nil {
		return out
	}
	for _, e := range ents {
		n := e.Name()
		if !strings.HasPrefix(n, "wlx") {
			continue
		}
		item := map[string]any{"interfaz": n, "estado": "abajo", "ip": ""}
		if b, err := os.ReadFile("/sys/class/net/" + n + "/operstate"); err == nil {
			item["estado"] = strings.TrimSpace(string(b))
		}
		if ip := Run(fmt.Sprintf("ip -4 addr show dev %s 2>/dev/null | awk '/inet /{print $2; exit}'", n), 6); ip != "" {
			item["ip"] = ip
		}
		out = append(out, item)
	}
	return out
}

// UplinkOK decide si la subida esta sana segun el medio. En Ethernet no hay
// SSID: mandan carrier e IPv4. En Wi-Fi, la asociacion (SSID).
func UplinkOK(medio, ssid string, carrier bool, ip string) bool {
	if medio == "ethernet" {
		return carrier && ip != ""
	}
	return ssid != ""
}

// APActivo decide si el AP esta arriba segun la salida configurada: en eth no
// hay hostapd, manda la IP 10.42.1.1 del AP cableado.
func APActivo(salidaAP string, hostapd bool, ethIP string) bool {
	if salidaAP == "eth" {
		return strings.Contains(ethIP, "10.42.1.1")
	}
	return hostapd
}

// ParseEstaciones extrae las estaciones de la salida de iw station dump.
// La linea "Station aa:..:ff (on wlan0)" solo aporta la MAC; lo demas se
// ignora y las MAC invalidas no entran (M3).
func ParseEstaciones(out string) []map[string]string {
	var l []map[string]string
	var cur map[string]string
	rxMac := func(s string) bool {
		f := strings.Split(s, ":")
		if len(f) != 6 {
			return false
		}
		for _, p := range f {
			if len(p) != 2 {
				return false
			}
			for _, c := range p {
				if !strings.ContainsRune("0123456789abcdefABCDEF", c) {
					return false
				}
			}
		}
		return true
	}
	for _, ln := range strings.Split(out, "\n") {
		t := strings.TrimSpace(ln)
		if strings.HasPrefix(t, "Station ") {
			f := strings.Fields(t)
			if len(f) < 2 || !rxMac(f[1]) {
				cur = nil
				continue
			}
			l = append(l, map[string]string{"mac": strings.ToLower(f[1])})
			cur = l[len(l)-1]
			continue
		}
		if cur == nil {
			continue
		}
		switch {
		case strings.HasPrefix(t, "signal:"):
			cur["senal"] = strings.TrimSpace(strings.TrimPrefix(t, "signal:"))
		case strings.HasPrefix(t, "rx bytes:"):
			cur["rx"] = strings.TrimSpace(strings.TrimPrefix(t, "rx bytes:"))
		case strings.HasPrefix(t, "tx bytes:"):
			cur["tx"] = strings.TrimSpace(strings.TrimPrefix(t, "tx bytes:"))
		case strings.HasPrefix(t, "connected time:"):
			cur["conectado"] = strings.TrimSpace(strings.TrimPrefix(t, "connected time:"))
		}
	}
	return l
}

var rxMacCompleta = regexp.MustCompile(`^([0-9a-fA-F]{2}:){5}[0-9a-fA-F]{2}$`)

// ParseHostapdSta lee el all_sta de hostapd_cli: solo las lineas que son
// una MAC completa cuentan; las lineas clave=valor llevan MACs en el valor.
func ParseHostapdSta(out string) []map[string]string {
	var l []map[string]string
	for _, ln := range strings.Split(out, "\n") {
		mac := strings.ToLower(strings.TrimSpace(ln))
		if rxMacCompleta.MatchString(mac) {
			l = append(l, map[string]string{"mac": mac})
		}
	}
	return l
}

// Estaciones obtiene las estaciones conectadas al AP. El driver Unisoc no
// expone station dump por iw, asi que hostapd_cli es la fuente principal.
func Estaciones() []map[string]string {
	ests := ParseHostapdSta(Run("hostapd_cli -i "+config.IfAP+" all_sta 2>/dev/null", 10))
	if len(ests) == 0 {
		ests = ParseEstaciones(Run("iw dev "+config.IfAP+" station dump 2>/dev/null", 10))
	}
	return ests
}

// Leases obtiene las concesiones DHCP
func Leases() []map[string]string {
	out := Run("cat /var/lib/misc/dnsmasq.leases 2>/dev/null", 8)
	var l []map[string]string
	for _, ln := range strings.Split(out, "\n") {
		f := strings.Fields(ln)
		if len(f) < 4 {
			continue
		}
		l = append(l, map[string]string{
			"ip": f[2], "mac": f[1], "host": f[3],
		})
	}
	return l
}

// ArmarClientes combina estaciones asociadas con leases y vecinos: solo las
// estaciones cuentan como clientes conectados (M3); los leases y la tabla de
// vecinos aportan ip/host si la MAC coincide, pero un lease vencido no es un
// equipo conectado.
func ArmarClientes(ests, ls, vecinos []map[string]string) []map[string]string {
	todos := map[string]map[string]string{}
	for _, e := range ests {
		mac := strings.ToLower(strings.TrimSpace(e["mac"]))
		if mac == "" {
			continue
		}
		todos[mac] = map[string]string{
			"mac": mac, "ip": "", "host": "", "senal": e["senal"],
			"rx": e["rx"], "tx": e["tx"], "conectado": e["conectado"],
		}
	}
	enriquecer := func(m, ip, host string) {
		c, ok := todos[strings.ToLower(strings.TrimSpace(m))]
		if !ok {
			return
		}
		if ip != "" && c["ip"] == "" {
			c["ip"] = ip
		}
		if host != "" && c["host"] == "" {
			c["host"] = host
		}
	}
	for _, d := range ls {
		enriquecer(d["mac"], d["ip"], d["host"])
	}
	for _, v := range vecinos {
		enriquecer(v["mac"], v["ip"], "")
	}
	out := make([]map[string]string, 0, len(todos))
	for _, v := range todos {
		out = append(out, v)
	}
	return out
}

// Clientes obtiene los clientes conectados (estaciones asociadas al AP)
func Clientes() []map[string]string {
	ests := Estaciones()
	ls := Leases()
	var vecinos []map[string]string
	ifaces := []string{config.IfAP}
	switch config.LeerModo()["salida_ap"] {
	case "wifi_eth", "eth":
		ifaces = append(ifaces, config.IfEthernet)
	}
	for _, iface := range ifaces {
		for _, ln := range strings.Split(Run("ip neigh show dev "+iface+" 2>/dev/null", 8), "\n") {
			f := strings.Fields(ln)
			if len(f) < 4 || !strings.Contains(ln, " lladdr ") {
				continue
			}
			vecinos = append(vecinos, map[string]string{"mac": f[2], "ip": f[0]})
		}
	}
	return ArmarClientes(ests, ls, vecinos)
}

// SeguridadAP arma el texto de seguridad del AP a partir de las claves del
// hostapd.conf. Solo mira wpa= (y la familia wpa_* de algoritmos): jamas
// wpa_passphrase, que el grep viejo "wpa" se tragaba y filtraba por
// /api/status (C1).
func SeguridadAP(conf map[string]string) string {
	v, ok := conf["wpa"]
	if !ok || v == "" {
		return ""
	}
	return "WPA" + v + "/PSK"
}

// InfoAP obtiene info del AP leyendo hostapd.conf. En salida_ap=eth no hay
// hostapd: el AP es end0 y se lee su IP.
func InfoAP() map[string]any {
	modo := config.LeerModo()
	if modo["salida_ap"] == "eth" {
		e := InfoEthernet()
		ip, _ := e["ip"].(string)
		estado := "abajo"
		if ip != "" {
			estado = "arriba"
		}
		return map[string]any{
			"interfaz": config.IfEthernet, "ip": ip, "mac": "", "subnet": "",
			"estado": estado, "ssid": "Ethernet", "bssid": "", "senal": "",
			"canal": 0, "frecuencia": "", "banda": "Ethernet", "seguridad": "cable",
		}
	}
	m := InfoIf(config.IfAP)
	conf := config.LeerKV("/opt/orangepi-repeter/configs/hostapd.conf")
	if v, ok := conf["ssid"]; ok {
		m["ssid"] = v
	}
	if v, ok := conf["channel"]; ok {
		if c := Atoi(v); c > 0 {
			m["canal"] = c
		}
	}
	if hw, ok := conf["hw_mode"]; ok {
		switch hw {
		case "a":
			m["banda"] = "5 GHz"
		case "g":
			m["banda"] = "2.4 GHz"
		}
	}
	if v := SeguridadAP(conf); v != "" {
		m["seguridad"] = v
	}
	if b, ok := m["bssid"].(string); ok && b == "" {
		if mac, ok := m["mac"].(string); ok {
			m["bssid"] = mac
		}
	}
	if c, ok := m["canal"].(int); ok && c > 0 {
		if f := CanalAFrec(c); f > 0 {
			m["frecuencia"] = fmt.Sprintf("%d MHz", f)
		}
	}
	if modo["salida_ap"] == "wifi_eth" {
		if ip, _ := InfoEthernet()["ip"].(string); ip != "" {
			m["ip_eth"] = ip
		}
	}
	return m
}

// SubidaInfo obtiene info de la interfaz de subida
func SubidaInfo() map[string]any {
	return InfoIf(config.IfSubida())
}

// CanalAFrec devuelve la frecuencia central en MHz de un canal
func CanalAFrec(c int) int {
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

func atoi(s string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}

// Estado obtiene el estado completo del sistema
func Estado() map[string]any {
	modo := config.LeerModo()
	sub := InfoIf(config.IfSubida())
	sub["medio"] = "usb"
	eth := InfoEthernet()
	if modo["uplink_tipo"] == "ethernet" {
		sub["medio"] = "ethernet"
		sub["carrier"] = eth["carrier"]
	}
	ap := InfoAP()

	if gw := Run("ip route show default 2>/dev/null | awk 'NR==1{print $3}'", 6); gw != "" {
		sub["gateway"] = gw
	} else {
		sub["gateway"] = ""
	}

	modoActual := modo["modo"]
	banda := modo["banda"]
	subred := modo["ap_subnet"] + ".0/24"
	switch modo["salida_ap"] {
	case "eth":
		subred = "10.42.1.0/24"
	case "wifi_eth":
		subred = modo["ap_subnet"] + ".0/24 + 10.42.1.0/24"
	}

	est := map[string]any{
		"uplink":          sub,
		"ap":              ap,
		"ethernet":        eth,
		"modo":            modoActual,
		"banda":           banda,
		"subred_clientes": subred,
		"sistema": map[string]string{
			"uptime":   Run("uptime -p 2>/dev/null | sed 's/^up //'", 6),
			"cpu":      strings.TrimSpace(Run("top -bn1 | grep '%Cpu' | awk '{print $2\"% user, \"$4\"% sys\"}'", 10)),
			"ram":      Run("free -m | awk '/^Mem:/{printf \"%d MB de %d MB\", $3, $2}'", 6),
			"temp":     TempCPU(),
			"disco":    UsoDisco(),
			"kernel":   Run("uname -r", 5),
			"uptime_s": Run("cut -d. -f1 /proc/uptime", 5),
		},
	}

	medio, _ := sub["medio"].(string)
	ssid, _ := sub["ssid"].(string)
	ipSub, _ := sub["ip"].(string)
	carrier, _ := eth["carrier"].(bool)
	ethIP, _ := eth["ip"].(string)
	hostapdOK := RunOK("pgrep -f 'hostapd .*hostapd.conf' >/dev/null", 6)
	salud := map[string]any{
		"uplink":   UplinkOK(medio, ssid, carrier, ipSub),
		"internet": RunOK("ping -c1 -W4 8.8.8.8 >/dev/null 2>&1", 8),
		"ap":       APActivo(modo["salida_ap"], hostapdOK, ethIP),
		"dnsmasq":  RunOK("pgrep -x dnsmasq >/dev/null", 6),
		"dhcp":     RunOK("ss -lun 2>/dev/null | grep -q ':67 '", 6),
		"dns":      RunOK("ss -lun 2>/dev/null | grep -q ':53 '", 6),
		"servicio": Run("systemctl is-active "+config.Servicio, 8),
		"nat":      strings.TrimSpace(Run("iptables -t nat -L POSTROUTING -n 2>/dev/null | grep -c MASQUERADE", 8)),
		"puente":   Run("ip -br link show br0 2>&1 | head -1", 6),
		"hora":     Run("date '+%F %T %Z'", 5),
		"web":      "ok",
	}

	// reloj
	estado := RelojEstado()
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

	// Latencia
	ms, jit, perd := -1, -1, 0
	if internet {
		ms, jit, perd = MedicionPing()
	}
	salud["latencia_ms"] = ms

	cs := Clientes()
	est["clientes"] = cs
	est["salud"] = salud
	est["ap_calidad"] = APCalidad(internet, ms, jit, perd, sub, len(cs))
	est["diagnostico"] = Diagnostico(salud, sub, ap, len(cs))
	est["modo_actual"] = map[string]string{
		"modo":  config.LeerModo()["modo"],
		"banda": config.LeerModo()["banda"],
	}
	return est
}

// TempCPU obtiene temperatura
func TempCPU() string {
	v := Run("cat /sys/class/thermal/thermal_zone0/temp 2>/dev/null", 5)
	n := Atoi(v)
	if n <= 0 {
		return ""
	}
	if n > 1000 {
		n = n / 1000
	}
	return strconv.Itoa(n) + " °C"
}

// UsoDisco obtiene uso de disco
func UsoDisco() string {
	l := strings.Fields(Run("df -h / | tail -1", 6))
	if len(l) < 5 {
		return ""
	}
	return l[2] + " de " + l[1] + " (" + l[4] + ")"
}

// RelojEstado devuelve "ok", "desfasado" o "sin_referencia"
func RelojEstado() string {
	a := Run("date +%s", 5)
	b := Run(`curl -sI --max-time 6 http://1.1.1.1 2>/dev/null | grep -i '^date:' | cut -d' ' -f2- | xargs -I{} date -u -d "{}" +%s`, 12)
	if b == "" {
		return "sin_referencia"
	}
	d := Atoi(a) - Atoi(b)
	if d > -3600 && d < 3600 {
		return "ok"
	}
	return "desfasado"
}

// bitrateMbps convierte "72.2 Mbit/s" al numero en Mbit/s
func BitrateMbps(s string) float64 {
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

func parseContadoresRed(linea string) (rx, tx uint64, ok bool) {
	f := strings.Fields(linea)
	if len(f) < 17 || !strings.HasSuffix(f[0], ":") {
		return 0, 0, false
	}
	r, e1 := strconv.ParseUint(f[1], 10, 64)
	t, e2 := strconv.ParseUint(f[9], 10, 64)
	if e1 != nil || e2 != nil {
		return 0, 0, false
	}
	return r, t, true
}

func rendimientoDesdeContadores(rx0, tx0, rx1, tx1 uint64, segundos float64) (float64, float64) {
	if segundos <= 0 || rx1 < rx0 || tx1 < tx0 {
		return 0, 0
	}
	return float64(rx1-rx0) * 8 / segundos / 1e6, float64(tx1-tx0) * 8 / segundos / 1e6
}

var rendimiento = struct {
	mu             sync.Mutex
	t              time.Time
	rx, tx         uint64
	bajada, subida float64
}{}

func leerContadores(ifname string) (uint64, uint64) {
	f, err := os.Open("/proc/net/dev")
	if err != nil {
		return 0, 0
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		linea := sc.Text()
		if !strings.HasPrefix(strings.TrimSpace(linea), ifname+":") {
			continue
		}
		rx, tx, ok := parseContadoresRed(linea)
		if ok {
			return rx, tx
		}
	}
	return 0, 0
}

// MedicionRendimiento calcula el ancho de banda real del uplink con el delta
// de contadores del kernel. La muestra se cachea 30 s para no bloquear la API y suavizar el ruido.
func MedicionRendimiento(ifname string) (bajada, subida float64) {
	rx, tx := leerContadores(ifname)
	ahora := time.Now()
	rendimiento.mu.Lock()
	defer rendimiento.mu.Unlock()
	if !rendimiento.t.IsZero() {
		if d := ahora.Sub(rendimiento.t).Seconds(); d >= 30 && rx >= rendimiento.rx && tx >= rendimiento.tx {
			rendimiento.bajada, rendimiento.subida = rendimientoDesdeContadores(rendimiento.rx, rendimiento.tx, rx, tx, d)
		}
	}
	if rendimiento.t.IsZero() || ahora.Sub(rendimiento.t) >= 30*time.Second {
		rendimiento.t, rendimiento.rx, rendimiento.tx = ahora, rx, tx
	}
	return rendimiento.bajada, rendimiento.subida
}

// IniciarMedicionRendimiento toma muestras cada 30 s desde que arranca el
// backend: asi /api/status ya trae el primer valor real sin esperar a que el
// navegador este abierto medio minuto.
func IniciarMedicionRendimiento() {
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			MedicionRendimiento(config.IfSubida())
		}
	}()
}

// MedicionPing mide la latencia con tres pings
func MedicionPing() (avg, jit, perd int) {
	out := Run("ping -c3 -i0.2 -W1 8.8.8.8 2>/dev/null", 10)
	if out == "" {
		return -1, -1, 0
	}
	for _, ln := range strings.Split(out, "\n") {
		ln = strings.TrimSpace(ln)
		f := strings.Fields(ln)
		for i, w := range f {
			if w == "packet" && i > 0 && strings.HasSuffix(f[i-1], "%") {
				perd = Atoi(strings.TrimSuffix(f[i-1], "%"))
			}
		}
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

// Diagnostico genera el diagnostico del sistema
func Diagnostico(salud map[string]any, sub, ap map[string]any, conec int) map[string]any {
	str := func(m map[string]any, k string) string { v, _ := m[k].(string); return v }
	apSSID, upSSID := str(ap, "ssid"), str(sub, "ssid")

	var dirs []map[string]string
	if ip := str(ap, "ip"); ip != "" && salud["ap"] == true {
		if i := strings.IndexByte(ip, '/'); i > 0 {
			ip = ip[:i]
		}
		nota := "Desde la red del punto de acceso"
		if apSSID != "" {
			nota += " \"" + apSSID + "\""
		}
		dirs = append(dirs, map[string]string{"url": "http://" + ip + ":8080", "nota": nota})
	}
	if ip := str(sub, "ip"); ip != "" {
		if i := strings.IndexByte(ip, '/'); i > 0 {
			ip = ip[:i]
		}
		nota := "Desde la red del router"
		if upSSID != "" {
			nota += " \"" + upSSID + "\""
		}
		dirs = append(dirs, map[string]string{"url": "http://" + ip + ":8080", "nota": nota})
	}
	if ip := str(ap, "ip_eth"); ip != "" && salud["ap"] == true {
		if i := strings.IndexByte(ip, '/'); i > 0 {
			ip = ip[:i]
		}
		dirs = append(dirs, map[string]string{"url": "http://" + ip + ":8080", "nota": "Desde la red Ethernet del punto de acceso"})
	}
	if dirs == nil {
		dirs = []map[string]string{}
	}

	switch {
	case salud["ap"] != true:
		return diagnosticoAPCaido(sub, ap, dirs, upSSID)
	case salud["uplink"] != true:
		return diagnosticoSinAsociacion(sub, ap, dirs, upSSID)
	case salud["internet"] != true:
		return diagnosticoSinInternet(sub, ap, dirs, upSSID)
	case esServicioDetenido(salud):
		return diagnosticoServicioDetenido(sub, ap, dirs, upSSID)
	case salud["dns"] == false:
		return diagnosticoSinDNS(sub, ap, dirs, upSSID)
	default:
		return diagnosticoOK(sub, ap, dirs, upSSID, conec)
	}
}

// esServicioDetenido cubre los estados terminales de systemctl is-active.
// activating y deactivating son transitorios (un reinicio en curso): no son
// una averia, y marcarla haria parpadear el panel cada vez que se aplica un
// cambio. El vacio significa que el comando no respondio: no se pudo comprobar,
// que tampoco es un fallo.
func esServicioDetenido(salud map[string]any) bool {
	s, _ := salud["servicio"].(string)
	return s == "inactive" || s == "failed" || s == "not-found"
}

func diagnosticoServicioDetenido(sub, ap map[string]any, dirs []map[string]string, upSSID string) map[string]any {
	return map[string]any{
		"motivo":      "servicio_detenido",
		"titulo":      "El servicio del repetidor esta detenido",
		"detalle":     "La red del punto de acceso y esta pagina siguen funcionando, pero el servicio que mantiene la conexion con el router esta detenido. Mientras la placa no se reinicie el enlace sigue, pero si se cae no se reconectara sola.",
		"direcciones": dirs,
		"pasos": []string{
			"Pulse Reiniciar en la seccion Sistema de esta misma pagina (apartado Mantenimiento).",
			"Compruebe en el detalle de comprobaciones, al final de la pagina, que la fila Servicio del repetidor pasa a Correcto.",
			"Si vuelve a detenerse, reinicie la placa: al encender, el servicio arranca solo.",
		},
	}
}

func diagnosticoAPCaido(sub, ap map[string]any, dirs []map[string]string, upSSID string) map[string]any {
	if config.LeerModo()["salida_ap"] == "eth" {
		return map[string]any{
			"motivo":      "ap_caido",
			"titulo":      "El AP Ethernet no tiene direccion",
			"detalle":     "end0 no tiene 10.42.1.1/24: el servicio del repetidor no alcanzo a configurar el AP cableado.",
			"direcciones": []map[string]string{},
			"pasos": []string{
				"Espere unos segundos: el servicio del repetidor se reinicia solo.",
				"Pulse Reiniciar en la seccion Sistema de esta misma pagina (apartado Mantenimiento).",
				"Conecte un cable a end0 y a un equipo para administrar la placa desde http://10.42.1.1:8080.",
			},
		}
	}
	return map[string]any{
		"motivo":      "ap_caido",
		"titulo":      "El punto de acceso esta detenido",
		"detalle":     "La placa no esta emitiendo su red wifi, asi que no hay forma de conectarse a ella para mirarla. El servicio del repetidor se reinicia solo cada 15 segundos; si sigue asi, hay que reiniciarlo a mano.",
		"direcciones": []map[string]string{},
		"pasos": []string{
			"Espere unos segundos: el servicio del repetidor se reinicia solo y levanta la red.",
			"Pulse Reiniciar en la seccion Sistema de esta misma pagina (apartado Mantenimiento).",
			"Si continua, reinicie la placa. Con ella apagada, espere 15 segundos antes de volver a encenderla.",
			"Con la placa encendida pero sin la tarjeta USB del router, esto es lo esperado: la web funciona igual y aparece aqui mismo.",
		},
	}
}

func diagnosticoSinAsociacion(sub, ap map[string]any, dirs []map[string]string, upSSID string) map[string]any {
	if medio, _ := sub["medio"].(string); medio == "ethernet" {
		detalle := "La placa no tiene enlace por cable con el router (end0 sin carrier) o no consiguio direccion DHCP. Se intentara de nuevo cada 15 segundos."
		if carrier, _ := sub["carrier"].(bool); carrier {
			detalle = "El cable esta conectado, pero end0 no consiguio direccion IP del router por DHCP. Se intentara de nuevo cada 15 segundos."
		}
		return map[string]any{
			"motivo":      "sin_asociacion",
			"titulo":      "Sin conexion por cable al router",
			"detalle":     detalle,
			"direcciones": []map[string]string{},
			"pasos": []string{
				"Compruebe que el cable Ethernet va del router a la placa y que el router esta encendido.",
				"Confirme que el router entrega direcciones DHCP por ese puerto.",
				"Pulse Reiniciar en la seccion Sistema (apartado Mantenimiento) para reintentar.",
				"Mientras tanto, la red del punto de acceso sigue disponible.",
			},
		}
	}
	detalle := "La placa esta encendida y su red wifi funciona, pero no encuentra ninguna red del router a la que conectarse. Se intentara de nuevo cada 15 segundos."
	if upSSID != "" {
		detalle = "La placa esta encendida y su red wifi funciona, pero no logra conectarse con el router \"" + upSSID + "\". Se intentara de nuevo cada 15 segundos."
	}
	return map[string]any{
		"motivo":      "sin_asociacion",
		"titulo":      "No hay senal del router",
		"detalle":     detalle,
		"direcciones": []map[string]string{},
		"pasos": []string{
			"Compruebe que el router esta encendido y que su luz de Internet no esta en rojo.",
			"Acercar la placa al router o compruebe que no hay paredes de hormigon o metal en medio.",
			"Compruebe en la seccion Sistema, apartado Redes del router, que la red de este router esta anotada. Si no esta, agreguela con Escanear redes o escribala a mano: ese apartado es el que guarda las redes a las que la placa puede conectarse.",
			"Pulse Reiniciar en la seccion Sistema (apartado Mantenimiento) para forzar un intento inmediato.",
			"Mientras tanto puede seguir usando la red del punto de acceso: transmite, aunque no tenga salida a Internet.",
		},
	}
}

func diagnosticoSinInternet(sub, ap map[string]any, dirs []map[string]string, upSSID string) map[string]any {
	return map[string]any{
		"motivo":      "sin_internet",
		"titulo":      "La placa se conecta al router pero no sale a Internet",
		"detalle":     "La placa ve el router y tiene direccion propia, pero no consigue salir. Lo mas probable es que el equipo este bloqueado por el cable del router, no por la placa.",
		"direcciones": []map[string]string{},
		"pasos": []string{
			"Cualquier equipo de la red del punto de acceso tiene internet y la placa no: la averia esta en el cable o en el router, no en el repetidor.",
			"Revise el cable de red del router y reinicie el router.",
			"Pulse Reiniciar en la seccion Sistema (apartado Mantenimiento): vuelve a armar la traduccion de direcciones.",
			"Revise el detalle de comprobaciones al final de esta misma pagina, que senala que comprobacion concreta falla.",
		},
	}
}

func diagnosticoSinDNS(sub, ap map[string]any, dirs []map[string]string, upSSID string) map[string]any {
	return map[string]any{
		"motivo":      "sin_dns",
		"titulo":      "Hay enlace, pero los sitios no cargan",
		"detalle":     "La placa se conecta al router y tiene salida, pero el resolvedor de nombres no responde. Los equipos obtienen direccion pero no pueden abrir paginas: es el fallo del hallazgo 12, y no se ve en la prueba de conexion.",
		"direcciones": []map[string]string{},
		"pasos": []string{
			"Pulse Reiniciar en la seccion Sistema (apartado Mantenimiento): es lo que resuelve este fallo.",
			"Revise que el apartado Detalle de comprobaciones marca Resolutor DNS en rojo.",
			"Este equipo se ve afectado, pero el resto de la red del router no. No es cosa del router.",
		},
	}
}

func diagnosticoOK(sub, ap map[string]any, dirs []map[string]string, upSSID string, conec int) map[string]any {
	medio := "wifi"
	switch config.LeerModo()["salida_ap"] {
	case "eth":
		medio = "cable Ethernet"
	case "wifi_eth":
		medio = "wifi y cable Ethernet"
	}
	det := "La placa se conecta al router, tiene salida a Internet y sirve la red por " + medio + " sin clientes conectados por ahora."
	if conec == 1 {
		det = "La placa se conecta al router, tiene salida a Internet y sirve la red por " + medio + " con 1 cliente conectado."
	} else if conec > 1 {
		det = fmt.Sprintf("La placa se conecta al router, tiene salida a Internet y sirve la red por %s con %d clientes conectados.", medio, conec)
	}
	return map[string]any{
		"motivo":      "ok",
		"titulo":      "Todo correcto",
		"detalle":     det,
		"direcciones": dirs,
		"pasos":       []string{},
	}
}

// APCalidad arma el objeto de las cuatro fichas de Punto de acceso
func APCalidad(internet bool, ms, jit, perd int, sub map[string]any, conec int) map[string]any {
	bajadaReal, subidaReal := MedicionRendimiento(config.IfSubida())
	var realBaj, realSub, mbHora any = nil, nil, nil
	if bajadaReal > 0 {
		realBaj = bajadaReal
		mbHora = bajadaReal * 450
	}
	if subidaReal > 0 {
		realSub = subidaReal
	}
	var bajada, subida, neg any = nil, nil, nil
	if v, ok := sub["rx_bitrate"].(string); ok && v != "" {
		if f := BitrateMbps(v); f > 0 {
			bajada = f
		}
	}
	if v, ok := sub["tx_bitrate"].(string); ok && v != "" {
		if f := BitrateMbps(v); f > 0 {
			subida = f
		}
	}
	if v, ok := sub["tx_bitrate"].(string); ok && v != "" {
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
	// Sin max_num_sta en hostapd.conf el max real es lo que soporte el
	// driver (no un numero inventado); va null, no 2007 (B6).
	var max any = nil
	if v := config.LeerKV("/opt/orangepi-repeter/configs/hostapd.conf")["max_num_sta"]; v != "" {
		if n := Atoi(v); n > 0 {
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
			"bajada":      bajada,
			"subida":      subida,
			"real_bajada": realBaj,
			"real_subida": realSub,
			"mb_por_hora": mbHora,
			"jitter_ms":   jitV,
			"negociada":   neg,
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

package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"sort"
	"strings"
	"time"

	"repetidor/internal/config"
	"repetidor/internal/service"
)

const MaxSalida = 24000

type Comando struct {
	ID     string `json:"id"`
	Grupo  string `json:"grupo"`
	Nombre string `json:"nombre"`
	Desc   string `json:"desc"`
	Cmd    string `json:"-"`
	// Subida es el sufijo tras "iw dev <iface>" para los comandos que dependen
	// de la interfaz de subida: se resuelve al ejecutar, no al arrancar el
	// proceso (hallazgo 19).
	Subida string `json:"-"`
}

var catalogo = []Comando{
	{ID: "iw_dev", Grupo: "Interfaz wifi", Nombre: "Ver las interfaces",
		Desc: "Lista las placas wifi y su modo.", Cmd: "iw dev"},
	{ID: "subida_link", Grupo: "Interfaz wifi", Nombre: "Detalle de la subida",
		Desc: "A que router esta unida, con que senal, canal y velocidad.", Subida: "link"},
	{ID: "subida_info", Grupo: "Interfaz wifi", Nombre: "Modo de la placa de subida",
		Desc: "Datos de la interfaz que se asocia al router.", Subida: "info"},
	{ID: "ap_info", Grupo: "Interfaz wifi", Nombre: "Modo del punto de acceso",
		Desc: "Datos de la interfaz que emite la red.", Cmd: "iw dev " + config.IfAP + " info"},
	{ID: "ap_scan", Grupo: "Interfaz wifi", Nombre: "Escanear redes",
		Desc: "Que redes se ven desde la placa y con que senal.", Cmd: "iw dev " + config.IfAP + " scan | grep -E '^BSSID|SSID:|signal:|freq:'"},
	{ID: "reg", Grupo: "Interfaz wifi", Nombre: "Dominio regulatorio",
		Desc: "El limite legal de potencia y canales por pais.", Cmd: "iw reg get"},
	{ID: "cap", Grupo: "Interfaz wifi", Nombre: "Capacidades de la placa",
		Desc: "Bandas y canales que soporta el hardware.",
		Cmd:  "iw list | grep -E '^Wiphy|^[[:space:]]*Band [0-9]+:|^[[:space:]]*Frequencies:|^[[:space:]]*\\* [0-9]+ MHz'"},
	{ID: "respaldo_info", Grupo: "Interfaz wifi", Nombre: "Placa wifi de respaldo",
		Desc: "Estado del segundo dongle USB.", Cmd: "iw dev wlxccbabd6ea9e9 info 2>&1 | head -6"},

	{ID: "link", Grupo: "Red", Nombre: "Interfaces de red",
		Desc: "Estado arriba/abajo de cada interfaz.", Cmd: "ip -br link"},
	{ID: "addr", Grupo: "Red", Nombre: "Direcciones IP",
		Desc: "Que IP tiene cada interfaz.", Cmd: "ip -br -4 addr"},
	{ID: "ruta", Grupo: "Red", Nombre: "Tabla de rutas",
		Desc: "A donde sale cada trafico.", Cmd: "ip route"},
	{ID: "dns", Grupo: "Red", Nombre: "Resolutor de nombres",
		Desc: "Que servidores DNS estan configurados.", Cmd: "cat /etc/resolv.conf"},
	{ID: "sockets", Grupo: "Red", Nombre: "Conexiones abiertas",
		Desc: "Que procesos tienen puertos abiertos.", Cmd: "ss -tunap | head -30"},
	{ID: "nat", Grupo: "Red", Nombre: "Reglas de NAT",
		Desc: "Las reglas que comparten la salida a internet.", Cmd: "iptables -t nat -L POSTROUTING -n -v"},
	{ID: "forward", Grupo: "Red", Nombre: "Reglas de reenvio",
		Desc: "Que trafico se permite pasar del AP al router.", Cmd: "iptables -L FORWARD -n -v"},
	{ID: "ping_google", Grupo: "Red", Nombre: "Prueba a Internet (8.8.8.8)",
		Desc: "Mide si hay salida a internet y cuanto tarda.", Cmd: "ping -c 4 -W 3 8.8.8.8"},
	{ID: "ping_cloud", Grupo: "Red", Nombre: "Prueba a Internet (1.1.1.1)",
		Desc: "Igual, pero contra otro servidor, por si uno filtra.", Cmd: "ping -c 4 -W 3 1.1.1.1"},
	{ID: "traceroute", Grupo: "Red", Nombre: "Ruta hacia Internet",
		Desc: "Por que/what saltos da hasta el destino.", Cmd: "traceroute -n -w 1 -q 1 -m 8 8.8.8.8 2>&1 | head -12"},
	{ID: "dns_test", Grupo: "Red", Nombre: "Resolver un nombre",
		Desc: "Comprueba si el DNS responde.", Cmd: "getent hosts github.com; getent hosts one.one.one.one"},

	{ID: "svc_rep", Grupo: "Servicio", Nombre: "Estado del repetidor",
		Desc: "Si el servicio esta activo y que hizo en el ultimo arranque.", Cmd: "systemctl status orangepi-repeter --no-pager -l | head -25"},
	{ID: "svc_web", Grupo: "Servicio", Nombre: "Estado de esta web",
		Desc: "Estado del backend que estas viendo.", Cmd: "systemctl status orangepi-webui --no-pager -l | head -20"},
	{ID: "log_rep", Grupo: "Servicio", Nombre: "Registro del punto de acceso",
		Desc: "Ultimas decisiones del script que levanta el AP.", Cmd: "tail -n 50 /var/log/repetidor.log"},
	{ID: "log_wifi", Grupo: "Servicio", Nombre: "Registro de la asociacion",
		Desc: "Con que red se asocio la placa de subida.", Cmd: "tail -n 30 /var/log/conectar-wifi.log"},
	{ID: "journal", Grupo: "Servicio", Nombre: "Registro del sistema",
		Desc: "Mensajes del servicio con detalle.", Cmd: "journalctl -u orangepi-repeter -n 40 --no-pager"},
	{ID: "leases", Grupo: "Servicio", Nombre: "Clientes que pidieron IP",
		Desc: "Direcciones entregadas por el DHCP del AP.", Cmd: "cat /var/lib/misc/dnsmasq.leases"},
	{ID: "estaciones", Grupo: "Servicio", Nombre: "Estadisticas de los conectados",
		Desc: "Trafico y tiempo de cada equipo asociado.", Cmd: "iw dev " + config.IfAP + " station dump"},

	{ID: "lsusb", Grupo: "Hardware", Nombre: "Dispositivos USB",
		Desc: "Modems, dongles y hubs conectados.", Cmd: "lsusb"},
	{ID: "lsmod_wifi", Grupo: "Hardware", Nombre: "Modulos wifi cargados",
		Desc: "Que driver maneja cada placa wifi.", Cmd: "lsmod | grep -E 'rt2|rtl8|cfg80211|mac80211|8189|8873|unisoc'"},
	{ID: "mem", Grupo: "Hardware", Nombre: "Memoria",
		Desc: "Cuanta RAM se esta usando.", Cmd: "free -h"},
	{ID: "disco", Grupo: "Hardware", Nombre: "Disco",
		Desc: "Espacio usado en la microSD.", Cmd: "df -h /"},
	{ID: "temp", Grupo: "Hardware", Nombre: "Temperatura",
		Desc: "Temperatura de la placa; si pasa de 80 C hay que ventilar.", Cmd: "v=$(cat /sys/class/thermal/thermal_zone0/temp 2>/dev/null); [ -n \"$v\" ] && echo \"$((v/1000)) C\" || echo 'sin sensor'"},
	{ID: "uptime", Grupo: "Hardware", Nombre: "Tiempo encendido",
		Desc: "Cuanto lleva la placa funcionando y cuantos carga tiene.", Cmd: "uptime"},
	{ID: "dmesg", Grupo: "Hardware", Nombre: "Mensajes del kernel",
		Desc: "Errores recientes del sistema.", Cmd: "dmesg | tail -n 30"},
}

var porID = func() map[string]Comando {
	m := map[string]Comando{}
	for _, c := range catalogo {
		m[c.ID] = c
	}
	return m
}()

func GetComandos(w http.ResponseWriter, r *http.Request) {
	grupos := map[string][]Comando{}
	for _, c := range catalogo {
		grupos[c.Grupo] = append(grupos[c.Grupo], c)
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
	JsonResp(w, map[string]any{"grupos": salida, "total": len(catalogo)})
}

func PostComando(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		ErrorResponse(w, "peticion invalida", 400)
		return
	}
	c, ok := porID[strings.TrimSpace(in.ID)]
	if !ok {
		ErrorResponse(w, "ese comando no esta en la lista", 400)
		return
	}
	cmd := c.Cmd
	if c.Subida != "" {
		if config.IfSubida() == config.IfEthernet {
			// end0 no es inalambrica: iw no aplica. Se muestra IP y carrier.
			cmd = "ip -br addr show " + config.IfEthernet + "; cat /sys/class/net/" + config.IfEthernet + "/carrier 2>/dev/null || true"
		} else {
			cmd = "iw dev " + config.IfSubida() + " " + c.Subida
		}
	}
	inicio := time.Now()
	salida := service.Run(cmd, 45)
	if len(salida) > MaxSalida {
		salida = salida[:MaxSalida] + "\n\n... (salida recortada)"
	}
	JsonResp(w, map[string]any{
		"id": c.ID, "nombre": c.Nombre, "cmd": cmd,
		"salida": salida, "ms": time.Since(inicio).Milliseconds(),
	})
}

// filtraSecretos B4: el panel de logs no debe reflejar lineas con secretos
// si algun dia un comando las imprimiera (psk=, passphrase=, password=).
func filtraSecretos(s string) string {
	if s == "" {
		return s
	}
	var out []string
	for _, ln := range strings.Split(s, "\n") {
		low := strings.ToLower(ln)
		if strings.Contains(low, "psk=") || strings.Contains(low, "passphrase=") ||
			strings.Contains(low, "password=") || strings.Contains(low, "wpa_passphrase") {
			out = append(out, "[linea ocultada: puede contener un secreto]")
			continue
		}
		out = append(out, ln)
	}
	return strings.Join(out, "\n")
}

func GetLogs(w http.ResponseWriter, r *http.Request) {
	n := Atoi(r.URL.Query().Get("n"))
	if n <= 0 || n > 400 {
		n = 120
	}
	rep := filtraSecretos(service.Run("tail -n "+fmt.Sprint(n)+" /var/log/repetidor.log", 10))
	wifi := filtraSecretos(service.Run("tail -n 30 /var/log/conectar-wifi.log", 8))
	partes := []string{}
	if rep != "" {
		partes = append(partes, "== punto de acceso =="+rep)
	}
	if wifi != "" {
		partes = append(partes, "== asociacion al router =="+wifi)
	}
	JsonResp(w, map[string]any{"log": strings.Join(partes, "\n\n")})
}

func GetHardware(w http.ResponseWriter, r *http.Request) {
	tipo := r.URL.Query().Get("tipo")
	if tipo == "iw" {
		JsonResp(w, map[string]any{"datos": service.Run("iw dev", 8)})
		return
	}
	JsonResp(w, map[string]any{"usb": service.Run("lsusb", 10), "modulos": service.Run("lsmod | sort", 10)})
}

func PostReiniciar(w http.ResponseWriter, r *http.Request) {
	que := r.URL.Query().Get("que")
	if que == "placa" {
		JsonResp(w, map[string]any{"status": "reiniciando", "nota": "La placa se apaga y vuelve a encenderse sola en unos 40 segundos."})
		go func() {
			time.Sleep(2 * time.Second)
			exec.Command("/sbin/shutdown", "-r", "now").Run()
		}()
		return
	}
	JsonResp(w, map[string]any{"status": "reiniciando", "servicio": "orangepi-repeter"})
	service.ReiniciarRepeter()
}

func GetIndex(w http.ResponseWriter, r *http.Request) {
	p := "/opt/orangepi-repeter/webui/frontend/index.html"
	b, err := os.ReadFile(p)
	if err != nil {
		http.Error(w, "falta index.html", 500)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(b)
}

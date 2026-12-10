package service

import (
	"strings"
	"testing"
)

// Fija el orden de prioridad de Diagnostico() y qué estados de servicio son
// avería. El panel de arriba de la web pinta literalmente estos motivos, así
// que un cambio de orden aquí se ve ahí.
func TestDiagnosticoOrdenYCasos(t *testing.T) {
	base := func() (map[string]any, map[string]any, map[string]any) {
		salud := map[string]any{"ap": true, "uplink": true, "internet": true, "dns": true, "servicio": "active"}
		sub := map[string]any{"ssid": "ARRIS-72F2", "ip": "192.168.0.8/24"}
		ap := map[string]any{"ssid": "ARRIS-72F2 2DO PISO", "ip": "10.42.0.1/24"}
		return salud, sub, ap
	}
	casos := []struct {
		nombre string
		poner  func(map[string]any)
		motivo string
	}{
		{"todo verde", func(s map[string]any) {}, "ok"},
		{"ap caido manda sobre todo", func(s map[string]any) { s["ap"] = false }, "ap_caido"},
		{"sin uplink", func(s map[string]any) { s["uplink"] = false }, "sin_asociacion"},
		{"sin internet", func(s map[string]any) { s["internet"] = false }, "sin_internet"},
		{"internet manda sobre servicio caido", func(s map[string]any) {
			s["internet"] = false
			s["servicio"] = "inactive"
		}, "sin_internet"},
		{"servicio inactive", func(s map[string]any) { s["servicio"] = "inactive" }, "servicio_detenido"},
		{"servicio failed", func(s map[string]any) { s["servicio"] = "failed" }, "servicio_detenido"},
		{"servicio not-found", func(s map[string]any) { s["servicio"] = "not-found" }, "servicio_detenido"},
		{"servicio manda sobre dns", func(s map[string]any) {
			s["servicio"] = "inactive"
			s["dns"] = false
		}, "servicio_detenido"},
		{"activating es transitorio, no averia", func(s map[string]any) { s["servicio"] = "activating" }, "ok"},
		{"deactivating es transitorio, no averia", func(s map[string]any) { s["servicio"] = "deactivating" }, "ok"},
		{"servicio vacio no se pudo comprobar", func(s map[string]any) { s["servicio"] = "" }, "ok"},
		{"sin dns", func(s map[string]any) { s["dns"] = false }, "sin_dns"},
	}
	for _, c := range casos {
		salud, sub, ap := base()
		c.poner(salud)
		d := Diagnostico(salud, sub, ap, 0)
		if got := d["motivo"]; got != c.motivo {
			t.Errorf("%s: motivo=%v, esperado %v", c.nombre, got, c.motivo)
		}
		if c.motivo == "servicio_detenido" {
			if d["titulo"] == nil || d["titulo"] == "" {
				t.Errorf("%s: servicio_detenido sin título", c.nombre)
			}
			if pasos, _ := d["pasos"].([]string); len(pasos) == 0 {
				t.Errorf("%s: servicio_detenido sin pasos", c.nombre)
			}
		}
	}
}

// --- Auditoría de bugs 2026-10: C1, M3, M5 (diagnosticoOK) ---

// C1: InfoAP filtraba wpa_passphrase junto a wpa=2 por el grep "wpa".
// SeguridadAP debe leer solo las claves de seguridad, nunca la passphrase.
func TestSeguridadAPNoFilaPassphrase(t *testing.T) {
	got := SeguridadAP(map[string]string{
		"wpa":                   "2",
		"wpa_passphrase":        "secreto-secreto-secreto",
		"wpa_key_mgmt":          "WPA-PSK",
		"rsn_pairwise":          "CCMP",
		"ignore_broadcast_ssid": "0",
	})
	if got != "WPA2/PSK" {
		t.Errorf("SeguridadAP = %q, esperado WPA2/PSK (sin passphrase)", got)
	}
	if got2 := SeguridadAP(map[string]string{"wpa": "3"}); got2 != "WPA3/PSK" {
		t.Errorf("SeguridadAP wpa=3 = %q, esperado WPA3/PSK", got2)
	}
	if got3 := SeguridadAP(map[string]string{}); got3 != "" {
		t.Errorf("SeguridadAP sin wpa = %q, esperado vacio", got3)
	}
	// La passphrase no debe aparecer en el resultado bajo ninguna circunstancia.
	if cont := SeguridadAP(map[string]string{"wpa_passphrase": "solo-pista"}); strings.Contains(cont, "solo-pista") || cont != "" {
		t.Errorf("SeguridadAP solo con passphrase = %q, esperado vacio", cont)
	}
}

// M3: la estacion "Station aa:... (on wlan0)" dejaba el sufijo en la MAC.
func TestParseEstaciones(t *testing.T) {
	out := `Station aa:bb:cc:dd:ee:ff (on wlan0)
	inactive time:	12 seconds
	rx bytes:	1234
	tx bytes:	5678
	signal:  	-52 dBm
	connected time:	120 seconds
Station 11:22:33:44:55:66 (on wlan0)
	signal:  	-70 dBm
Station no-es-mac (on wlan0)
	signal:  	-40 dBm
`
	ests := ParseEstaciones(out)
	if len(ests) != 2 {
		t.Fatalf("ParseEstaciones devolvio %d, esperado 2 (la MAC invalida se ignora)", len(ests))
	}
	if ests[0]["mac"] != "aa:bb:cc:dd:ee:ff" {
		t.Errorf("mac[0] = %q, esperado sin sufijo (on wlan0)", ests[0]["mac"])
	}
	if ests[0]["senal"] != "-52 dBm" || ests[0]["conectado"] != "120 seconds" {
		t.Errorf("estacion 0 incompleta: %v", ests[0])
	}
}

// M3: un lease DHCP vencido no es un cliente conectado: solo las estaciones
// asociadas cuentan; los leases aportan ip/host si la MAC coincide.
func TestArmarClientesSoloEstaciones(t *testing.T) {
	ests := []map[string]string{{"mac": "aa:bb:cc:dd:ee:ff", "senal": "-50 dBm"}}
	ls := []map[string]string{
		{"mac": "aa:bb:cc:dd:ee:ff", "ip": "10.42.0.50", "host": "celular"},
		{"mac": "de:ad:be:ef:00:01", "ip": "10.42.0.99", "host": "fantasma"},
	}
	vec := []map[string]string{
		{"mac": "de:ad:be:ef:00:02", "ip": "10.42.0.98"},
	}
	c := ArmarClientes(ests, ls, vec)
	if len(c) != 1 {
		t.Fatalf("ArmarClientes devolvio %d, esperado 1 (solo la estacion asociada): %v", len(c), c)
	}
	if c[0]["ip"] != "10.42.0.50" || c[0]["host"] != "celular" || c[0]["senal"] != "-50 dBm" {
		t.Errorf("cliente sin datos del lease: %v", c[0])
	}
}

// M5: diagnosticoOK debe poder informar cuantos clientes hay sin inventar.
func TestDiagnosticoOKDetalle(t *testing.T) {
	d := diagnosticoOK(map[string]any{}, map[string]any{}, nil, "", 2)
	det, _ := d["detalle"].(string)
	if det == "" || !strings.Contains(det, "2") {
		t.Errorf("diagnosticoOK.detalle = %q, esperado mencion de 2 clientes", det)
	}
	d0 := diagnosticoOK(map[string]any{}, map[string]any{}, nil, "", 0)
	det0, _ := d0["detalle"].(string)
	if !strings.Contains(det0, "sin clientes conectados") {
		t.Errorf("con 0 clientes el detalle debe decir 'sin clientes conectados': %q", det0)
	}
}

// M5: APCalidad no debe inventar max=2007; sin max_num_sta va null.
func TestAPCalidadMaxNoInventado(t *testing.T) {
	q := APCalidad(true, 20, 3, 0, map[string]any{}, 0)
	cap, ok := q["capacidad"].(map[string]any)
	if !ok {
		t.Fatal("APCalidad sin capacidad")
	}
	if cap["max"] != nil {
		t.Errorf("capacidad.max = %v, esperado null sin max_num_sta en hostapd.conf", cap["max"])
	}
}

// M2/R-03: la maquina de estados del reinicio coalescido.
func TestCoalescer(t *testing.T) {
	var c coalescer
	if !c.pide() {
		t.Fatal("el primer pedido debe correr")
	}
	if c.pide() {
		t.Error("el segundo pedido, con uno en curso, no debe correr: queda pendiente")
	}
	if !c.fin() {
		t.Error("al terminar con pendiente anotado debe pedir otro reinicio")
	}
	if c.fin() {
		t.Error("sin pendiente no debe pedir otro")
	}
	if !c.pide() {
		t.Error("liberado, el siguiente pedido debe correr")
	}
}

func TestParseContadoresRed(t *testing.T) {
	linea := "  wlxc83a35ae2b24: 1000 10 0 0 0 0 0 0 2000 20 0 0 0 0 0 0"
	rx, tx, ok := parseContadoresRed(linea)
	if !ok || rx != 1000 || tx != 2000 {
		t.Errorf("parseContadoresRed = %d, %d, %v; esperado 1000, 2000, true", rx, tx, ok)
	}
	if _, _, ok := parseContadoresRed("linea invalida"); ok {
		t.Error("una linea sin contadores no debe aceptarse")
	}
}

func TestRendimientoDesdeContadores(t *testing.T) {
	bajada, subida := rendimientoDesdeContadores(1000, 2000, 106000, 202000, 10)
	if bajada <= 0.08 || bajada >= 0.09 {
		t.Errorf("bajada = %f Mbps, esperado ~0.084", bajada)
	}
	if subida <= 0.15 || subida >= 0.17 {
		t.Errorf("subida = %f Mbps, esperado ~0.16", subida)
	}
	if b, s := rendimientoDesdeContadores(106000, 202000, 1000, 2000, 10); b != 0 || s != 0 {
		t.Errorf("contadores que se reinician no deben dar positivo: %f, %f", b, s)
	}
	if b, s := rendimientoDesdeContadores(1000, 2000, 1000, 2000, 10); b != 0 || s != 0 {
		t.Errorf("sin trafico debe dar 0: %f, %f", b, s)
	}
}

// hostapd_cli all_sta imprime la MAC sola y luego lineas clave=valor que
// tambien contienen MACs: solo cuenta la linea completa que es una MAC.
func TestParseHostapdSta(t *testing.T) {
	out := `aa:ef:3f:58:ce:c6
flags=[AUTH][ASSOC][AUTHORIZED]
aid=0
dot11RSNAStatsSTAAddress=aa:ef:3f:58:ce:c6
rx_packets=42
11:22:33:44:55:66
flags=[AUTH][ASSOC]
inactive_msec=0
`
	ests := ParseHostapdSta(out)
	if len(ests) != 2 {
		t.Fatalf("ParseHostapdSta devolvio %d, esperado 2: %v", len(ests), ests)
	}
	if ests[0]["mac"] != "aa:ef:3f:58:ce:c6" || ests[1]["mac"] != "11:22:33:44:55:66" {
		t.Errorf("MACs incorrectas: %v", ests)
	}
}

// Con 0 clientes el "por usuario" no puede dividir: debe quedar null, nunca
// +Inf/NaN que romperia la serializacion JSON.
func TestAPCalidadCapacidadSinClientes(t *testing.T) {
	q := APCalidad(true, 10, 2, 0, map[string]any{"rx_bitrate": "13.0 MBit/s", "tx_bitrate": "65.0 MBit/s"}, 0)
	c, ok := q["capacidad"].(map[string]any)
	if !ok {
		t.Fatal("capacidad no es mapa")
	}
	if c["clientes"] != 0 {
		t.Errorf("clientes = %v, esperado 0", c["clientes"])
	}
	if c["por_usuario_mbps"] != nil {
		t.Errorf("por_usuario_mbps = %v, esperado nil", c["por_usuario_mbps"])
	}
}

func TestAPCalidadCapacidadConClientes(t *testing.T) {
	q := APCalidad(true, 10, 2, 0, map[string]any{"rx_bitrate": "20.0 MBit/s", "tx_bitrate": "65.0 MBit/s"}, 2)
	c := q["capacidad"].(map[string]any)
	if c["clientes"] != 2 {
		t.Errorf("clientes = %v, esperado 2", c["clientes"])
	}
	if v, ok := c["por_usuario_mbps"].(float64); !ok || v != 10 {
		t.Errorf("por_usuario_mbps = %v, esperado 10", c["por_usuario_mbps"])
	}
}

// El uplink Ethernet no tiene SSID: si se evaluara como WiFi quedaria siempre
// "sin conexion" aunque haya cable e IP.
func TestUplinkOKPorMedio(t *testing.T) {
	casos := []struct {
		nombre, medio, ssid string
		carrier             bool
		ip                  string
		ok                  bool
	}{
		{"wifi asociado", "usb", "ARRIS-72F2", false, "192.168.0.5", true},
		{"wifi sin ssid", "usb", "", false, "", false},
		{"ethernet con carrier e ip", "ethernet", "", true, "192.168.0.5", true},
		{"ethernet sin carrier", "ethernet", "", false, "192.168.0.5", false},
		{"ethernet sin ip", "ethernet", "", true, "", false},
	}
	for _, c := range casos {
		if got := UplinkOK(c.medio, c.ssid, c.carrier, c.ip); got != c.ok {
			t.Errorf("%s: UplinkOK = %v, esperado %v", c.nombre, got, c.ok)
		}
	}
}

// En salida_ap=eth no hay hostapd: el AP se evalúa por la IP del puerto cableado.
func TestAPActivoPorSalida(t *testing.T) {
	casos := []struct {
		nombre   string
		salida   string
		hostapd  bool
		ethIP    string
		esperado bool
	}{
		{"eth con IP", "eth", false, "10.42.1.1/24", true},
		{"eth sin IP", "eth", false, "", false},
		{"wifi con hostapd", "wifi", true, "", true},
		{"wifi sin hostapd", "wifi", false, "", false},
		{"wifi_eth con hostapd", "wifi_eth", true, "", true},
	}
	for _, c := range casos {
		if got := APActivo(c.salida, c.hostapd, c.ethIP); got != c.esperado {
			t.Errorf("%s: APActivo = %v, esperado %v", c.nombre, got, c.esperado)
		}
	}
}

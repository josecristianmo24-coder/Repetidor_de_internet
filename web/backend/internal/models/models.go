package models

// Station representa una estación conectada al AP
type Station struct {
	MAC    string `json:"mac"`
	Signal string `json:"signal"`
	Rx     string `json:"rx"`
	Tx     string `json:"tx"`
	Segs   string `json:"segundos"`
}

// Lease representa una concesión DHCP
type Lease struct {
	IP      string `json:"ip"`
	MAC     string `json:"mac"`
	Nombre  string `json:"nombre"`
	Cliente string `json:"host_id"`
}

// StationClient representa un cliente conectado con info combinada
type StationClient struct {
	MAC       string `json:"mac"`
	IP        string `json:"ip"`
	Host      string `json:"host"`
	Signal    string `json:"senal"`
	Rx        string `json:"rx"`
	Tx        string `json:"tx"`
	Connected string `json:"conectado"`
}

// InterfaceInfo representa la información de una interfaz de red
type InterfaceInfo struct {
	Interfaz   string `json:"interfaz"`
	IP         string `json:"ip"`
	MAC        string `json:"mac"`
	Subnet     string `json:"subnet"`
	Estado     string `json:"estado"`
	SSID       string `json:"ssid"`
	BSSID      string `json:"bssid"`
	Senal      string `json:"senal"`
	Canal      int    `json:"canal"`
	Frecuencia string `json:"frecuencia"`
	TxBitrate  string `json:"tx_bitrate"`
	RxBitrate  string `json:"rx_bitrate"`
	ModoWifi   string `json:"modo_wifi"`
	Gateway    string `json:"gateway"`
}

// SistemaInfo representa información del sistema
type SistemaInfo struct {
	Uptime  string `json:"uptime"`
	CPU     string `json:"cpu"`
	RAM     string `json:"ram"`
	Temp    string `json:"temp"`
	Disco   string `json:"disco"`
	Kernel  string `json:"kernel"`
	UptimeS string `json:"uptime_s"`
}

// Salud del sistema
type Salud struct {
	Uplink      bool   `json:"uplink"`
	Internet    bool   `json:"internet"`
	AP          bool   `json:"ap"`
	DNSMasq     bool   `json:"dnsmasq"`
	DHCP        bool   `json:"dhcp"`
	DNS         bool   `json:"dns"`
	Servicio    string `json:"servicio"`
	NAT         string `json:"nat"`
	Puente      string `json:"puente"`
	Hora        string `json:"hora"`
	Web         string `json:"web"`
	LatenciaMs  int    `json:"latencia_ms"`
	RelojEstado string `json:"reloj_estado"`
	RelojOK     *bool  `json:"reloj_ok"` // nil = sin_referencia
}

// APInfo representa la información del AP
type APInfo struct {
	Interfaz   string `json:"interfaz"`
	IP         string `json:"ip"`
	MAC        string `json:"mac"`
	Subnet     string `json:"subnet"`
	Estado     string `json:"estado"`
	SSID       string `json:"ssid"`
	BSSID      string `json:"bssid"`
	Senal      string `json:"senal"`
	Canal      int    `json:"canal"`
	Frecuencia string `json:"frecuencia"`
	TxBitrate  string `json:"tx_bitrate"`
	RxBitrate  string `json:"rx_bitrate"`
	ModoWifi   string `json:"modo_wifi"`
	Banda      string `json:"banda"`
	Seguridad  string `json:"seguridad"`
}

// UplinkInfo representa la información del uplink
type UplinkInfo struct {
	Interfaz   string `json:"interfaz"`
	IP         string `json:"ip"`
	MAC        string `json:"mac"`
	Subnet     string `json:"subnet"`
	Estado     string `json:"estado"`
	SSID       string `json:"ssid"`
	BSSID      string `json:"bssid"`
	Senal      string `json:"senal"`
	Canal      int    `json:"canal"`
	Frecuencia string `json:"frecuencia"`
	TxBitrate  string `json:"tx_bitrate"`
	RxBitrate  string `json:"rx_bitrate"`
	ModoWifi   string `json:"modo_wifi"`
	Gateway    string `json:"gateway"`
}

// APConfig representa la configuración del AP
type APConfig struct {
	Modos       []ModoConfig  `json:"modos"`
	Bandas      []BandaConfig `json:"bandas"`
	AvisoPuente string        `json:"aviso_puente"`
	Modo        string        `json:"modo"`
	Banda       string        `json:"banda"`
	SSIDIndep   string        `json:"ssid_indep"`
	PassIndep   string        `json:"pass_indep"`
	Subnet      string        `json:"subnet"`
	RangoDHCP   string        `json:"rango_dhcp"`
	Lease       string        `json:"lease"`
	IPAP        string        `json:"ip_ap"`
}

type ModoConfig struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
	Desc   string `json:"desc"`
}

type BandaConfig struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
	Desc   string `json:"desc"`
}

// APQuality representa la calidad del AP
type APQuality struct {
	Consumo     ConsumoInfo     `json:"consumo"`
	Velocidad   VelocidadInfo   `json:"velocidad"`
	Estabilidad EstabilidadInfo `json:"estabilidad"`
	Capacidad   CapacidadInfo   `json:"capacidad"`
}

type ConsumoInfo struct {
	GBH          *float64          `json:"gb_h"`
	Actividad    []ActividadInfo   `json:"actividad"`
	Dispositivos []DispositivoInfo `json:"dispositivos"`
}

type ActividadInfo struct {
	Nombre string  `json:"n"`
	GBH    float64 `json:"gb_h"`
}

type DispositivoInfo struct {
	Nombre  string  `json:"n"`
	GBTotal float64 `json:"gb_total"`
	GBH     float64 `json:"gb_h"`
}

type VelocidadInfo struct {
	Bajada    *float64 `json:"bajada"`
	Subida    *float64 `json:"subida"`
	JitterMs  *int     `json:"jitter_ms"`
	Negociada *string  `json:"negociada"`
}

type EstabilidadInfo struct {
	SNR        *float64 `json:"snr"`
	RSSI       *int     `json:"rssi"`
	JitterMs   *int     `json:"jitter_ms"`
	PerdidaPct *int     `json:"perdida_pct"`
}

type CapacidadInfo struct {
	Clientes       int      `json:"clientes"`
	Max            int      `json:"max"`
	PorUsuarioMbps *float64 `json:"por_usuario_mbps"`
	Ctrl           string   `json:"ctrl"`
}

// ModoConfig actual
type ModoActual struct {
	Modo      string `json:"modo"`
	Banda     string `json:"banda"`
	SSIDIndep string `json:"ssid_indep"`
	PassIndep string `json:"pass_indep"`
	Subnet    string `json:"subnet"`
	RangoDHCP string `json:"rango_dhcp"`
	Lease     string `json:"lease"`
	IPAP      string `json:"ip_ap"`
}

// RedRouter representa una red de router guardada
type RedRouter struct {
	SSID   string `json:"ssid"`
	Clave  string `json:"clave"`
	BSSID  string `json:"bssid"`
	Linea  int    `json:"linea"`
	Activa bool   `json:"activa"`
	Indice int    `json:"indice"`
}

// ScanResult representa un resultado de escaneo
type ScanResult struct {
	BSSID string `json:"BSSID"`
	SSID  string `json:"SSID"`
	Senal string `json:"Senal"`
	Freq  string `json:"Freq"`
	Canal string `json:"Canal"`
	DBm   int    `json:"DBm"`
}

// Diagnostico representa el diagnóstico del sistema
type Diagnostico struct {
	OK          bool        `json:"ok"`
	Motivo      string      `json:"motivo"`
	Titulo      string      `json:"titulo"`
	Detalle     string      `json:"detalle"`
	Direcciones []Direccion `json:"direcciones"`
	Pasos       []string    `json:"pasos"`
}

type Direccion struct {
	URL  string `json:"url"`
	Nota string `json:"nota"`
}

// Estado completo del sistema
type EstadoCompleto struct {
	Uplink         UplinkInfo      `json:"uplink"`
	AP             APInfo          `json:"ap"`
	Modo           string          `json:"modo"`
	Banda          string          `json:"banda"`
	SubredClientes string          `json:"subred_clientes"`
	Sistema        SistemaInfo     `json:"sistema"`
	Clientes       []StationClient `json:"clientes"`
	Salud          Salud           `json:"salud"`
	APCalidad      APQuality       `json:"ap_calidad"`
	Diagnostico    Diagnostico     `json:"diagnostico"`
}

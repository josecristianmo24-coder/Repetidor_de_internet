package auth

import (
	"fmt"
	"testing"
	"time"
)

// B1: el limitador crecía sin tope por IP distinta (DoS de memoria con
// flood desde IPs distintas). Tras el fix el mapa queda acotado y las
// entradas viejas se purgan.
func TestLimiterAcotado(t *testing.T) {
	l := newLimiter()
	for i := 0; i < 20000; i++ {
		l.permite(fmt.Sprintf("10.99.%d.%d", i/256%256, i%256))
	}
	l.mu.Lock()
	n := len(l.intentos)
	l.mu.Unlock()
	if n > 5000 {
		t.Errorf("limiter con %d IPs sin purgar, esperado acotado (<5000)", n)
	}
}

// B1: las entradas expiradas (>10 min) no deben quedarse.
func TestLimiterPurgaExpiradas(t *testing.T) {
	l := newLimiter()
	l.mu.Lock()
	l.intentos["1.2.3.4"] = []time.Time{time.Now().Add(-time.Hour)}
	l.ultimo = time.Now().Add(-time.Hour) // fuerza el pase de limpieza
	l.mu.Unlock()
	l.permite("5.6.7.8")
	l.mu.Lock()
	_, ok := l.intentos["1.2.3.4"]
	n := len(l.intentos)
	l.mu.Unlock()
	if ok || n > 2 {
		t.Errorf("expiradas no purgadas: ok=%v n=%d", ok, n)
	}
}

// B2: rand.Read con error no debe producir un token adivinable.
func TestCrearSesionTokenUnico(t *testing.T) {
	ip := "10.42.0.2"
	a := ses.crear(ip)
	b := ses.crear(ip)
	if a == "" || b == "" || a == b {
		t.Fatalf("tokens invalidos: %q %q", a, b)
	}
	if len(a) != 64 {
		t.Errorf("token de %d chars, esperado 64 (32 bytes hex)", len(a))
	}
}

// B3: al volver a autenticarse desde la misma IP, las sesiones anteriores
// dejan de valer.
func TestReauthInvalidaSesionesPrevias(t *testing.T) {
	ip := "10.42.0.7"
	ses.crear("192.168.0.9") // otra IP: no se toca
	vieja := ses.crear(ip)
	if !ses.valido(vieja) {
		t.Fatal("la sesion recien creada debe ser valida")
	}
	ses.borrarOtrosDe(ip)
	if ses.valido(vieja) {
		t.Error("la sesion previa de la misma IP debe quedar invalida")
	}
}

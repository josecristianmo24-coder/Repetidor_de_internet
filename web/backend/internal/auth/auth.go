package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	CookieNombre = "repeter_sesion"
	sesionTTL    = 12 * time.Hour
)

var (
	hashClave []byte
	ses       = newSesiones()
	lim       = newLimiter()
)

type sesion struct {
	exp time.Time
	ip  string
}

type sesiones struct {
	mu sync.Mutex
	m  map[string]sesion
}

func newSesiones() *sesiones { return &sesiones{m: map[string]sesion{}} }

func (s *sesiones) crear(ip string) string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		log.Printf("sesion: sin entropia disponible: %v", err)
		return ""
	}
	tok := hex.EncodeToString(b)
	s.mu.Lock()
	s.m[tok] = sesion{exp: time.Now().Add(sesionTTL), ip: ip}
	s.mu.Unlock()
	return tok
}

// borrarOtrosDe invalida todas las sesiones previas de la misma IP: al
// volver a autenticarse, la sesion vieja no queda viva por 12 horas.
func (s *sesiones) borrarOtrosDe(ip string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for tok, x := range s.m {
		if x.ip == ip {
			delete(s.m, tok)
		}
	}
}

func (s *sesiones) valido(tok string) bool {
	if tok == "" {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	x, ok := s.m[tok]
	if !ok || time.Now().After(x.exp) {
		if ok {
			delete(s.m, tok)
		}
		return false
	}
	return true
}

func (s *sesiones) borrar(tok string) {
	s.mu.Lock()
	delete(s.m, tok)
	s.mu.Unlock()
}

const limiterMaxIPs = 4096

type limiter struct {
	mu       sync.Mutex
	intentos map[string][]time.Time
	ultimo   time.Time
}

func newLimiter() *limiter {
	return &limiter{intentos: map[string][]time.Time{}}
}

// sweep purga intentos vencidos de todas las IPs y acota el mapa: un flood
// desde muchas IPs distintas no puede crecer el mapa sin limite (B1).
func (l *limiter) sweep(ahora time.Time) {
	if ahora.Sub(l.ultimo) < time.Minute {
		return
	}
	l.sweepForzoso(ahora)
}

func (l *limiter) sweepForzoso(ahora time.Time) {
	l.ultimo = ahora
	for ip, ts := range l.intentos {
		limpia := []time.Time{}
		for _, t := range ts {
			if ahora.Sub(t) < 10*time.Minute {
				limpia = append(limpia, t)
			}
		}
		if len(limpia) == 0 {
			delete(l.intentos, ip)
		} else {
			l.intentos[ip] = limpia
		}
	}
	// El tope no se aplica aqui vaciando el mapa (le devolveria la ventana
	// de intentos al atacante): quien expulsa es permite() con la IP mas
	// vieja, una por una (R-01).
}

func (l *limiter) permite(ip string) (bool, int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	ahora := time.Now()
	l.sweep(ahora)
	previos := l.intentos[ip]
	limpia := []time.Time{}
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
	// Un flood masivo llega entradas nuevas mas rapido que el barrido por
	// tiempo: al pasar del tope se barre y, si sigue lleno, se descarta la
	// IP con el intento mas viejo (nunca todas: vaciar el mapa le devolveria
	// la ventana de 6 intentos al atacante — R-01 de la revision IA B).
	if len(l.intentos) > limiterMaxIPs {
		l.sweepForzoso(ahora)
	}
	for len(l.intentos) > limiterMaxIPs {
		var masVieja string
		var tMasVieja time.Time
		for otra, ts := range l.intentos {
			if masVieja == "" {
				masVieja, tMasVieja = otra, ts[0]
				continue
			}
			if ts[0].Before(tMasVieja) {
				masVieja, tMasVieja = otra, ts[0]
			}
		}
		if masVieja == "" {
			break
		}
		delete(l.intentos, masVieja)
	}
	return true, 0
}

func (l *limiter) exito(ip string) {
	l.mu.Lock()
	delete(l.intentos, ip)
	l.mu.Unlock()
}

func errorJSON(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]any{"error": msg, "codigo": code})
}

// CargarHash lee el hash SHA-256 de la clave web desde webauth.conf.
func CargarHash() error {
	b, err := os.ReadFile("/opt/orangepi-repeter/configs/webauth.conf")
	if err != nil {
		return fmt.Errorf("no se puede leer clave: %v", err)
	}
	h := strings.TrimSpace(string(b))
	if len(h) != 64 {
		return fmt.Errorf("hash debe tener 64 caracteres")
	}
	raw, err := hex.DecodeString(h)
	if err != nil {
		return fmt.Errorf("hash invalido: %v", err)
	}
	hashClave = raw
	return nil
}

// ClaveCorrecta compara en tiempo constante contra el hash cargado.
func ClaveCorrecta(p string) bool {
	sum := sha256.Sum256([]byte(p))
	return subtle.ConstantTimeCompare(sum[:], hashClave) == 1
}

// SesionDe devuelve el token de sesión de la cookie, o vacío.
func SesionDe(r *http.Request) string {
	c, err := r.Cookie(CookieNombre)
	if err != nil {
		return ""
	}
	return c.Value
}

// SesionValida expone la validación de token para los handlers.
func SesionValida(tok string) bool { return ses.valido(tok) }

// CrearSesion genera un token nuevo y lo registra asociado a la IP. Devuelve
// vacio si el sistema no tiene entropia (el login debe fallar, no entregar
// un token predecible).
func CrearSesion(ip string) string { return ses.crear(ip) }

// BorrarSesionesDeIP invalida todas las sesiones activas de esa IP.
func BorrarSesionesDeIP(ip string) { ses.borrarOtrosDe(ip) }

// BorrarSesion invalida el token.
func BorrarSesion(tok string) { ses.borrar(tok) }

// PermiteIntento aplica el límite de intentos de login por IP.
func PermiteIntento(ip string) (bool, int) { return lim.permite(ip) }

// MarcaExito limpia el contador de intentos tras un login válido.
func MarcaExito(ip string) { lim.exito(ip) }

// RequiereAuth es el middleware que protege las rutas de la API.
func RequiereAuth(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !ses.valido(SesionDe(r)) {
			errorJSON(w, "sesion no valida o vencida", 401)
			return
		}
		h(w, r)
	}
}

// LogClaveIncorrecta registra un intento fallido.
func LogClaveIncorrecta(ip string) {
	log.Printf("clave incorrecta desde %s", ip)
}

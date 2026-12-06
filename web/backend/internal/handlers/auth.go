package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"repetidor/internal/auth"
)

func PostLogin(w http.ResponseWriter, r *http.Request) {
	ip := r.RemoteAddr
	if i := strings.LastIndex(ip, ":"); i > 0 {
		ip = ip[:i]
	}
	if ok, espera := auth.PermiteIntento(ip); !ok {
		ErrorResponse(w, fmt.Sprintf("demasiados intentos. Probá en %d segundos", espera), 429)
		return
	}
	var in struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		ErrorResponse(w, "petición inválida", 400)
		return
	}
	if !auth.ClaveCorrecta(in.Password) {
		auth.LogClaveIncorrecta(ip)
		ErrorResponse(w, "clave incorrecta", 401)
		return
	}
	auth.MarcaExito(ip)
	// B3: al reautenticarse desde la misma IP, las sesiones anteriores dejan
	// de valer en lugar de seguir vivas hasta el TTL.
	auth.BorrarSesionesDeIP(ip)
	tok := auth.CrearSesion(ip)
	if tok == "" {
		ErrorResponse(w, "no se pudo crear la sesion", 500)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: auth.CookieNombre, Value: tok, Path: "/",
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
		MaxAge: int((12 * time.Hour).Seconds()),
	})
	JsonResp(w, map[string]any{"status": "ok"})
}

func PostLogout(w http.ResponseWriter, r *http.Request) {
	auth.BorrarSesion(auth.SesionDe(r))
	http.SetCookie(w, &http.Cookie{Name: auth.CookieNombre, Value: "", Path: "/", MaxAge: -1})
	JsonResp(w, map[string]any{"status": "ok"})
}

func GetSession(w http.ResponseWriter, r *http.Request) {
	ok := auth.SesionValida(auth.SesionDe(r))
	JsonResp(w, map[string]any{"autenticado": ok})
}

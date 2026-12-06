package main

import (
	"log"
	"net/http"

	"repetidor/internal/auth"
	"repetidor/internal/config"
	"repetidor/internal/handlers"
	"repetidor/internal/service"
)

const puerto = ":8080"

func main() {
	if err := auth.CargarHash(); err != nil {
		log.Fatalf("no puedo arrancar sin clave de acceso: %v", err)
	}
	service.IniciarMedicionRendimiento()

	mux := http.NewServeMux()

	// Archivos estáticos del frontend (index.html, CSS, módulos ES6)
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(config.BaseDir+"/webui/frontend"))))

	// Autenticación (sin sesión previa)
	mux.HandleFunc("/api/login", handlers.PostLogin)
	mux.HandleFunc("/api/logout", handlers.PostLogout)
	mux.HandleFunc("/api/session", handlers.GetSession)

	// Estado y diagnóstico
	mux.HandleFunc("/api/status", auth.RequiereAuth(handlers.GetStatus))

	// Modo y banda
	mux.HandleFunc("/api/modo", auth.RequiereAuth(porMetodo(map[string]http.HandlerFunc{
		http.MethodGet:  handlers.GetModo,
		http.MethodPost: handlers.PostModo,
	})))
	mux.HandleFunc("/api/modo-indep", auth.RequiereAuth(porMetodo(map[string]http.HandlerFunc{
		http.MethodPost: handlers.PostIndep,
	})))

	// Redes del router
	mux.HandleFunc("/api/redes", auth.RequiereAuth(porMetodo(map[string]http.HandlerFunc{
		http.MethodGet:  handlers.GetRedes,
		http.MethodPost: handlers.PostRedes,
	})))
	mux.HandleFunc("/api/redes/borrar", auth.RequiereAuth(porMetodo(map[string]http.HandlerFunc{
		http.MethodPost: handlers.DelRedes,
	})))
	mux.HandleFunc("/api/escanear", auth.RequiereAuth(handlers.GetEscanea))

	// Terminal, comandos, logs y hardware
	mux.HandleFunc("/api/comandos", auth.RequiereAuth(handlers.GetComandos))
	mux.HandleFunc("/api/comando", auth.RequiereAuth(porMetodo(map[string]http.HandlerFunc{
		http.MethodPost: handlers.PostComando,
	})))
	mux.HandleFunc("/api/logs", auth.RequiereAuth(handlers.GetLogs))
	mux.HandleFunc("/api/hardware", auth.RequiereAuth(handlers.GetHardware))
	mux.HandleFunc("/api/reiniciar", auth.RequiereAuth(porMetodo(map[string]http.HandlerFunc{
		http.MethodPost: handlers.PostReiniciar,
	})))

	// Portada
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		handlers.GetIndex(w, r)
	})

	log.Printf("Iniciando servidor en %s", puerto)
	log.Fatal(http.ListenAndServe(puerto, mux))
}

// porMetodo enruta según el método HTTP; 405 si no está en el mapa.
func porMetodo(m map[string]http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if h, ok := m[r.Method]; ok {
			h(w, r)
			return
		}
		handlers.ErrorResponse(w, "método no permitido", 405)
	}
}

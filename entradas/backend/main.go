package main

import (
	"net/http"
	"candelaria-entradas-backend/db"
	"candelaria-entradas-backend/handlers"
)

func enableCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*") // ⚠️ Solo en desarrollo
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		// Responder a preflight requests (OPTIONS)
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, r)
	}
}

func main() {
	db.InitDB()

	// Rutas de autenticación
	http.HandleFunc("/api/auth/register", enableCORS(handlers.Register))
	http.HandleFunc("/api/auth/login", enableCORS(handlers.Login))
	http.HandleFunc("/api/auth/logout", enableCORS(handlers.Logout))
	http.HandleFunc("/api/auth/tickets", enableCORS(handlers.RequireAuth(handlers.GetUserTickets)))

	// Rutas para eventos
	http.HandleFunc("/api/eventos", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			handlers.GetEventos(w, r)
		case "POST":
			handlers.CreateEvento(w, r)
		default:
			http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		}
	}))

	// Ruta para obtener evento por ID
	http.HandleFunc("/api/eventos/", enableCORS(handlers.GetEventoPorId))

	// Rutas para tipos de entrada
	http.HandleFunc("/api/tipos-entrada", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			handlers.GetTiposEntrada(w, r)
		case "POST":
			handlers.CreateTipoEntrada(w, r)
		default:
			http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		}
	}))

	// Ruta para buscar tipos de entrada
	http.HandleFunc("/api/tipos-entrada/search", enableCORS(handlers.SearchTiposEntrada))

	// Ruta para obtener tipo de entrada por ID
	http.HandleFunc("/api/tipos-entrada/", enableCORS(handlers.GetTipoEntradaPorId))

	// Rutas para ventas
	http.HandleFunc("/api/ventas", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			handlers.GetVentas(w, r)
		case "POST":
			handlers.CreateVenta(w, r) // This function will need to be updated to associate with user
		default:
			http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		}
	}))

	// Ruta para obtener ventas por evento
	http.HandleFunc("/api/ventas/evento/", enableCORS(handlers.GetVentasPorEvento))

	println("Servidor de entradas corriendo en http://localhost:8081")
	http.ListenAndServe(":8081", nil)
}
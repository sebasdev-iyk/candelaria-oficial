package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"candelaria-entradas-backend/db"
	"candelaria-entradas-backend/models"
)

func GetEventos(w http.ResponseWriter, r *http.Request) {
	rows, err := db.DB.Query("SELECT id, nombre_evento, fecha_evento FROM eventos")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	eventos := []models.Evento{}
	for rows.Next() {
		var e models.Evento
		var nombreEvento sql.NullString
		
		err := rows.Scan(&e.ID, &nombreEvento, &e.FechaEvento)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if nombreEvento.Valid {
			e.NombreEvento = nombreEvento.String
		} else {
			e.NombreEvento = "Festividad de la Candelaria" // Valor por defecto
		}

		eventos = append(eventos, e)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(eventos)
}

func GetTiposEntrada(w http.ResponseWriter, r *http.Request) {
	rows, err := db.DB.Query("SELECT id, zona, precio, stock_inicial, stock_actual FROM tipos_entrada")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	tiposEntrada := []models.TipoEntrada{}
	for rows.Next() {
		var te models.TipoEntrada
		
		err := rows.Scan(&te.ID, &te.Zona, &te.Precio, &te.StockInicial, &te.StockActual)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		tiposEntrada = append(tiposEntrada, te)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tiposEntrada)
}

func GetVentas(w http.ResponseWriter, r *http.Request) {
	rows, err := db.DB.Query("SELECT id_venta, id_tipo_entrada, id_evento, fecha_venta, monto_pagado FROM ventas")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	ventas := []models.Venta{}
	for rows.Next() {
		var v models.Venta
		
		err := rows.Scan(&v.ID, &v.IDTipoEntrada, &v.IDEVENTO, &v.FechaVenta, &v.MontoPagado)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		ventas = append(ventas, v)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ventas)
}

func CreateEvento(w http.ResponseWriter, r *http.Request) {
	var e models.Evento
	if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var nombreEvento *string
	if e.NombreEvento != "" {
		nombreEvento = &e.NombreEvento
	} // Si es vacío, permanecerá como NULL

	query := `INSERT INTO eventos (nombre_evento, fecha_evento) VALUES ($1, $2) RETURNING id`
	err := db.DB.QueryRow(query, nombreEvento, e.FechaEvento).Scan(&e.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(e)
}

func CreateTipoEntrada(w http.ResponseWriter, r *http.Request) {
	var te models.TipoEntrada
	if err := json.NewDecoder(r.Body).Decode(&te); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Si no se proporciona stock inicial, usar 100 como valor por defecto
	if te.StockInicial == 0 {
		te.StockInicial = 100
	}
	// El stock actual debe coincidir con el stock inicial al crear
	if te.StockActual == 0 {
		te.StockActual = te.StockInicial
	}

	query := `INSERT INTO tipos_entrada (zona, precio, stock_inicial, stock_actual) VALUES ($1, $2, $3, $4) RETURNING id`
	err := db.DB.QueryRow(query, te.Zona, te.Precio, te.StockInicial, te.StockActual).Scan(&te.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(te)
}

func CreateVenta(w http.ResponseWriter, r *http.Request) {
	var v models.Venta
	if err := json.NewDecoder(r.Body).Decode(&v); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Verificar stock disponible
	var stockActual int
	err := db.DB.QueryRow("SELECT stock_actual FROM tipos_entrada WHERE id = $1", v.IDTipoEntrada).Scan(&stockActual)
	if err != nil {
		http.Error(w, "Tipo de entrada no encontrado", http.StatusNotFound)
		return
	}
	
	if stockActual <= 0 {
		http.Error(w, "No hay stock disponible para este tipo de entrada", http.StatusBadRequest)
		return
	}

	// Registrar la venta
	query := `INSERT INTO ventas (id_tipo_entrada, id_evento, monto_pagado) VALUES ($1, $2, $3) RETURNING id_venta`
	err = db.DB.QueryRow(query, v.IDTipoEntrada, v.IDEVENTO, v.MontoPagado).Scan(&v.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Actualizar stock
	_, err = db.DB.Exec("UPDATE tipos_entrada SET stock_actual = stock_actual - 1 WHERE id = $1", v.IDTipoEntrada)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(v)
}

func SearchTiposEntrada(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		http.Error(w, "Parámetro de búsqueda 'q' es requerido", http.StatusBadRequest)
		return
	}

	// Escapar caracteres especiales para evitar problemas con LIKE
	escapedQuery := strings.ReplaceAll(query, `%`, `\%`)
	escapedQuery = strings.ReplaceAll(escapedQuery, `_`, `\_`)
	// Agregar comodines para búsqueda parcial
	likeQuery := "%" + escapedQuery + "%"

	rows, err := db.DB.Query(`
		SELECT id, zona, precio, stock_inicial, stock_actual 
		FROM tipos_entrada 
		WHERE zona ILIKE $1`,
		likeQuery)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	tiposEntrada := []models.TipoEntrada{}
	for rows.Next() {
		var te models.TipoEntrada
		
		err := rows.Scan(&te.ID, &te.Zona, &te.Precio, &te.StockInicial, &te.StockActual)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		tiposEntrada = append(tiposEntrada, te)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tiposEntrada)
}

func GetEventoPorId(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/eventos/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID de evento inválido", http.StatusBadRequest)
		return
	}

	var e models.Evento
	var nombreEvento sql.NullString
	
	err = db.DB.QueryRow("SELECT id, nombre_evento, fecha_evento FROM eventos WHERE id = $1", id).Scan(&e.ID, &nombreEvento, &e.FechaEvento)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Evento no encontrado", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if nombreEvento.Valid {
		e.NombreEvento = nombreEvento.String
	} else {
		e.NombreEvento = "Festividad de la Candelaria" // Valor por defecto
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(e)
}

func GetTipoEntradaPorId(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/tipos-entrada/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID de tipo de entrada inválido", http.StatusBadRequest)
		return
	}

	var te models.TipoEntrada
	
	err = db.DB.QueryRow("SELECT id, zona, precio, stock_inicial, stock_actual FROM tipos_entrada WHERE id = $1", id).Scan(&te.ID, &te.Zona, &te.Precio, &te.StockInicial, &te.StockActual)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Tipo de entrada no encontrado", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(te)
}

func GetVentasPorEvento(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/ventas/evento/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID de evento inválido", http.StatusBadRequest)
		return
	}

	rows, err := db.DB.Query("SELECT id_venta, id_tipo_entrada, id_evento, fecha_venta, monto_pagado FROM ventas WHERE id_evento = $1", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	ventas := []models.Venta{}
	for rows.Next() {
		var v models.Venta
		
		err := rows.Scan(&v.ID, &v.IDTipoEntrada, &v.IDEVENTO, &v.FechaVenta, &v.MontoPagado)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		ventas = append(ventas, v)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ventas)
}
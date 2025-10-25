package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"candelaria-entradas-backend/db"
	c "candelaria-entradas-backend/models"
	"candelaria-entradas-backend/utils"
)

// Register handles user registration
func Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var user c.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if user.Email == "" || user.Password == "" || user.FullName == "" {
		http.Error(w, "Email, password, and full name are required", http.StatusBadRequest)
		return
	}

	// Hash the password
	if err := user.HashPassword(); err != nil {
		http.Error(w, "Error hashing password", http.StatusInternalServerError)
		return
	}

	// Insert user into database
	query := `INSERT INTO usuarios (email, password, full_name) VALUES ($1, $2, $3) RETURNING id`
	var userID int
	err := db.DB.QueryRow(query, user.Email, user.Password, user.FullName).Scan(&userID)
	if err != nil {
		http.Error(w, "Error creating user: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Create a session for the newly registered user
	sessionID, err := utils.CreateSession(userID, user.Email)
	if err != nil {
		http.Error(w, "Error creating session", http.StatusInternalServerError)
		return
	}

	// Return success response with session ID
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":   "User created successfully",
		"user_id":   userID,
		"sessionID": sessionID,
	})
}

// Login handles user login
func Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var credentials struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&credentials); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if credentials.Email == "" || credentials.Password == "" {
		http.Error(w, "Email and password are required", http.StatusBadRequest)
		return
	}

	// Get user from database
	var user c.User
	query := `SELECT id, email, password, full_name FROM usuarios WHERE email = $1`
	err := db.DB.QueryRow(query, credentials.Email).Scan(
		&user.ID,
		&user.Email,
		&user.Password,
		&user.FullName,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Invalid credentials", http.StatusUnauthorized)
			return
		}
		http.Error(w, "Error querying user", http.StatusInternalServerError)
		return
	}

	// Check password
	if !user.CheckPassword(credentials.Password) {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	// Create a session for the user
	sessionID, err := utils.CreateSession(user.ID, user.Email)
	if err != nil {
		http.Error(w, "Error creating session", http.StatusInternalServerError)
		return
	}

	// Return success response with session ID
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":   "Login successful",
		"user_id":   user.ID,
		"email":     user.Email,
		"full_name": user.FullName,
		"sessionID": sessionID,
	})
}

// Logout handles user logout
func Logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	sessionID := getSessionID(r)
	if sessionID == "" {
		http.Error(w, "No session found", http.StatusUnauthorized)
		return
	}

	// Destroy the session
	utils.DestroySession(sessionID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Logout successful",
	})
}

// GetUserTickets returns the tickets purchased by the logged-in user
func GetUserTickets(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, _, err := getUserFromSession(r)
	if err != nil {
		http.Error(w, "Unauthorized: "+err.Error(), http.StatusUnauthorized)
		return
	}

	// Query to get user's tickets with event and type information
	query := `
		SELECT 
			v.id_venta,
			e.nombre_evento,
			t.zona,
			e.fecha_evento,
			v.fecha_venta
		FROM ventas v
		LEFT JOIN eventos e ON v.id_evento = e.id
		LEFT JOIN tipos_entrada t ON v.id_tipo_entrada = t.id
		WHERE v.user_id = $1
		ORDER BY v.fecha_venta DESC
	`

	rows, err := db.DB.Query(query, userID)
	if err != nil {
		http.Error(w, "Error fetching user tickets: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	tickets := []c.UserTicket{}
	for rows.Next() {
		var ticket c.UserTicket
		var eventoNombre sql.NullString
		
		err := rows.Scan(&ticket.VentaID, &eventoNombre, &ticket.Zona, &ticket.FechaEvento, &ticket.FechaCompra)
		if err != nil {
			http.Error(w, "Error scanning ticket: "+err.Error(), http.StatusInternalServerError)
			return
		}
		
		if eventoNombre.Valid {
			ticket.EventoNombre = eventoNombre.String
		} else {
			ticket.EventoNombre = "Festividad de la Candelaria"
		}
		
		ticket.UserID = userID
		ticket.ID = ticket.VentaID // Use venta ID as ticket ID for simplicity
		
		tickets = append(tickets, ticket)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tickets)
}



// RequireAuth middleware to protect routes
func RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, _, err := getUserFromSession(r)
		if err != nil {
			http.Error(w, "Unauthorized: "+err.Error(), http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	}
}
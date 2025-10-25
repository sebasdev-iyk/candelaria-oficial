package utils

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"time"
)

// Session represents a user session
type Session struct {
	UserID    int
	Email     string
	CreatedAt time.Time
}

// In-memory session store (in production you'd use Redis or similar)
var sessions = make(map[string]Session)

// generateSessionID generates a random session ID
func generateSessionID() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// CreateSession creates a new session for the user
func CreateSession(userID int, email string) (string, error) {
	sessionID, err := generateSessionID()
	if err != nil {
		return "", err
	}

	session := Session{
		UserID:    userID,
		Email:     email,
		CreatedAt: time.Now(),
	}

	sessions[sessionID] = session
	return sessionID, nil
}

// ValidateSession validates the session ID and returns the user ID and email
func ValidateSession(sessionID string) (int, string, error) {
	session, exists := sessions[sessionID]
	if !exists {
		return 0, "", fmt.Errorf("session not found")
	}

	// Check if session is expired (24 hours)
	if time.Since(session.CreatedAt) > 24*time.Hour {
		delete(sessions, sessionID) // Clean up expired session
		return 0, "", fmt.Errorf("session expired")
	}

	return session.UserID, session.Email, nil
}

// DestroySession removes the session
func DestroySession(sessionID string) {
	delete(sessions, sessionID)
}
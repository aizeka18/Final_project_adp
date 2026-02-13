package utils

import (
	"crypto/rand"
	"encoding/base64"
	"sync"
	"time"
)

type sessionRecord struct {
	UserID    int64
	ExpiresAt time.Time
	CreatedAt time.Time
}

var (
	sessionsMu sync.RWMutex
	sessions   = map[string]sessionRecord{}
)

// NewSessionToken creates a token, stores token->userID with expiry, returns token.
func NewSessionToken(userID int64, expiresAt time.Time) (string, error) {
	token, err := newToken(32)
	if err != nil {
		return "", err
	}

	if expiresAt.IsZero() {
		expiresAt = time.Now().UTC().Add(14 * 24 * time.Hour)
	}

	sessionsMu.Lock()
	sessions[token] = sessionRecord{
		UserID:    userID,
		ExpiresAt: expiresAt.UTC(),
		CreatedAt: time.Now().UTC(),
	}
	sessionsMu.Unlock()

	return token, nil
}

// GetSessionUserID resolves userID by token if exists and not expired.
func GetSessionUserID(token string) (int64, bool) {
	if token == "" {
		return 0, false
	}

	sessionsMu.RLock()
	rec, ok := sessions[token]
	sessionsMu.RUnlock()
	if !ok {
		return 0, false
	}

	if time.Now().UTC().After(rec.ExpiresAt) {
		// cleanup expired
		sessionsMu.Lock()
		delete(sessions, token)
		sessionsMu.Unlock()
		return 0, false
	}

	return rec.UserID, true
}

// DeleteSession removes session by token.
func DeleteSession(token string) {
	if token == "" {
		return
	}
	sessionsMu.Lock()
	delete(sessions, token)
	sessionsMu.Unlock()
}

func newToken(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

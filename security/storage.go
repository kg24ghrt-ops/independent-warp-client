// SPDX-License-Identifier: GPL-2.0-only

// Package security provides encrypted credential and sensitive-data storage.
// Implementations use platform-appropriate secure storage (Android
// EncryptedSharedPreferences / KeyStore, macOS Keychain, Windows
// Credential Manager, Linux Secret Service). Plaintext storage of
// credentials is forbidden.
package security

import (
	"errors"
)

// Store persists and retrieves sensitive credentials encrypted at rest.
type Store interface {
	// Store serializes and encrypts value under key.
	Store(key string, value interface{}) error
	// Load decrypts and deserializes value stored under key into value.
	Load(key string, value interface{}) error
	// Delete removes the value stored under key.
	Delete(key string) error
}

// ErrNotFound is returned when a key has no stored value.
var ErrNotFound = errors.New("security: key not found")

// ErrUnavailable is returned when secure storage is unavailable on the platform.
var ErrUnavailable = errors.New("security: secure storage unavailable")

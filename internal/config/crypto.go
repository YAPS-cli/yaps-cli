package config

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"golang.org/x/crypto/argon2"
)

var (
	// ErrInvalidPassword is returned when the password is incorrect
	ErrInvalidPassword = errors.New("invalid password")
	// ErrInvalidCiphertext is returned when the ciphertext is invalid
	ErrInvalidCiphertext = errors.New("invalid ciphertext")
)

// Encryption parameters for Argon2
const (
	argonTime      = 1
	argonMemory    = 64 * 1024 // 64 MB
	argonThreads   = 4
	argonKeyLength = 32
	argonSaltLength = 16
)

// nonceSize is the size of the nonce for AES-GCM
const nonceSize = 12

// Encrypt encrypts the sensitive config data with the given password
func (c *Config) Encrypt(password string) error {
	if c.Encrypted {
		return errors.New("config is already encrypted")
	}

	// Gather sensitive data
	sensitiveData := c.GetSensitiveData()
	if sensitiveData["gcpClientId"] == "" && sensitiveData["gcpClientSecret"] == "" {
		return errors.New("no sensitive data to encrypt")
	}

	// Marshal the sensitive data to JSON
	data, err := json.Marshal(sensitiveData)
	if err != nil {
		return fmt.Errorf("failed to marshal sensitive data: %w", err)
	}

	// Generate a random salt
	salt := make([]byte, argonSaltLength)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return fmt.Errorf("failed to generate salt: %w", err)
	}

	// Derive key from password
	key := deriveKey(password, salt)

	// Create cipher block
	block, err := aes.NewCipher(key)
	if err != nil {
		return fmt.Errorf("failed to create cipher: %w", err)
	}

	// Create GCM mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return fmt.Errorf("failed to create GCM: %w", err)
	}

	// Generate nonce
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return fmt.Errorf("failed to generate nonce: %w", err)
	}

	// Encrypt and seal
	ciphertext := gcm.Seal(nil, nonce, data, nil)

	// Combine salt + nonce + ciphertext
	combined := make([]byte, 0, len(salt)+len(nonce)+len(ciphertext))
	combined = append(combined, salt...)
	combined = append(combined, nonce...)
	combined = append(combined, ciphertext...)

	// Encode to base64 for JSON storage
	c.EncryptedData = make([]byte, base64.StdEncoding.EncodedLen(len(combined)))
	base64.StdEncoding.Encode(c.EncryptedData, combined)

	// Clear sensitive data and mark as encrypted
	c.ClearSensitive()
	c.Encrypted = true

	return nil
}

// Decrypt decrypts the sensitive config data with the given password
func (c *Config) Decrypt(password string) error {
	if !c.Encrypted {
		return errors.New("config is not encrypted")
	}

	if len(c.EncryptedData) == 0 {
		return errors.New("no encrypted data found")
	}

	// Decode from base64
	combined := make([]byte, base64.StdEncoding.DecodedLen(len(c.EncryptedData)))
	n, err := base64.StdEncoding.Decode(combined, c.EncryptedData)
	if err != nil {
		return fmt.Errorf("failed to decode encrypted data: %w", err)
	}
	combined = combined[:n]

	// Extract components
	if len(combined) < argonSaltLength+nonceSize {
		return ErrInvalidCiphertext
	}

	salt := combined[:argonSaltLength]
	nonce := combined[argonSaltLength : argonSaltLength+nonceSize]
	ciphertext := combined[argonSaltLength+nonceSize:]

	// Derive key from password
	key := deriveKey(password, salt)

	// Create cipher block
	block, err := aes.NewCipher(key)
	if err != nil {
		return fmt.Errorf("failed to create cipher: %w", err)
	}

	// Create GCM mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return fmt.Errorf("failed to create GCM: %w", err)
	}

	// Decrypt
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return ErrInvalidPassword
	}

	// Unmarshal the sensitive data
	var sensitiveData map[string]string
	if err := json.Unmarshal(plaintext, &sensitiveData); err != nil {
		return fmt.Errorf("failed to unmarshal sensitive data: %w", err)
	}

	// Set the sensitive data
	c.SetSensitiveData(sensitiveData)
	c.Encrypted = false
	c.EncryptedData = nil

	return nil
}

// deriveKey derives an encryption key from a password using Argon2
func deriveKey(password string, salt []byte) []byte {
	return argon2.IDKey(
		[]byte(password),
		salt,
		argonTime,
		argonMemory,
		argonThreads,
		argonKeyLength,
	)
}

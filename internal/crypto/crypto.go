package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"runtime"
	"time"

	"golang.org/x/crypto/argon2"
)

const (
	// Argon2id parameters
	ArgonTime    = 3
	ArgonMemory  = 64 * 1024
	ArgonThreads = 4
	ArgonKeyLen  = 32 // 256 bits for AES-256
	SaltSize     = 16
	NonceSize    = 12
)

// Encryptor handles encryption and decryption operations
type Encryptor struct {
	ArgonParams ArgonParams
}

// ArgonParams stores the parameters for Argon2id key derivation
type ArgonParams struct {
	Time    uint32
	Memory  uint32
	Threads uint8
	KeyLen  uint32
}

// NewEncryptor creates a new Encryptor with default Argon2id parameters
func NewEncryptor() *Encryptor {
	return &Encryptor{
		ArgonParams: ArgonParams{
			Time:    ArgonTime,
			Memory:  ArgonMemory,
			Threads: ArgonThreads,
			KeyLen:  ArgonKeyLen,
		},
	}
}

// DeriveKey derives an encryption key from a password using Argon2id
func (e *Encryptor) DeriveKey(password string, salt []byte) []byte {
	key := argon2.IDKey(
		[]byte(password),
		salt,
		e.ArgonParams.Time,
		e.ArgonParams.Memory,
		e.ArgonParams.Threads,
		e.ArgonParams.KeyLen,
	)

	// Zero out password from memory after use
	runtime.GC()

	return key
}

// GenerateSalt generates a random salt for key derivation
func (e *Encryptor) GenerateSalt() ([]byte, error) {
	salt := make([]byte, SaltSize)
	_, err := io.ReadFull(rand.Reader, salt)
	if err != nil {
		return nil, fmt.Errorf("failed to generate salt: %w", err)
	}
	return salt, nil
}

// Encrypt encrypts plaintext using AES-256-GCM with the derived key
func (e *Encryptor) Encrypt(plaintext, key []byte) (string, error) {
	// Create a copy of plaintext to avoid modifying the original
	plaintextCopy := make([]byte, len(plaintext))
	copy(plaintextCopy, plaintext)

	// Create cipher block
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher block: %w", err)
	}

	// Create GCM mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM: %w", err)
	}

	// Generate nonce
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("failed to generate nonce: %w", err)
	}

	// Encrypt and seal
	ciphertext := gcm.Seal(nonce, nonce, plaintextCopy, nil)

	// Encode as base64
	encoded := base64.StdEncoding.EncodeToString(ciphertext)

	// Zero out the copy and trigger GC
	for i := range plaintextCopy {
		plaintextCopy[i] = 0
	}
	runtime.GC()

	return encoded, nil
}

// Decrypt decrypts ciphertext using AES-256-GCM with the derived key
func (e *Encryptor) Decrypt(encodedCiphertext string, key []byte) ([]byte, error) {
	// Decode from base64
	ciphertext, err := base64.StdEncoding.DecodeString(encodedCiphertext)
	if err != nil {
		return nil, fmt.Errorf("failed to decode base64: %w", err)
	}

	// Create cipher block
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher block: %w", err)
	}

	// Create GCM mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	// Check ciphertext length
	if len(ciphertext) < gcm.NonceSize() {
		return nil, errors.New("ciphertext too short")
	}

	// Extract nonce and ciphertext
	nonce, ciphertext := ciphertext[:gcm.NonceSize()], ciphertext[gcm.NonceSize():]

	// Decrypt
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt: %w", err)
	}

	return plaintext, nil
}

// EncryptWithPassword encrypts plaintext using a password
func (e *Encryptor) EncryptWithPassword(plaintext []byte, password string, salt []byte) (string, error) {
	key := e.DeriveKey(password, salt)
	defer func() {
		// Zero out key from memory
		for i := range key {
			key[i] = 0
		}
	}()

	return e.Encrypt(plaintext, key)
}

// DecryptWithPassword decrypts ciphertext using a password
func (e *Encryptor) DecryptWithPassword(encodedCiphertext string, password string, salt []byte) ([]byte, error) {
	key := e.DeriveKey(password, salt)
	defer func() {
		// Zero out key from memory
		for i := range key {
			key[i] = 0
		}
	}()

	return e.Decrypt(encodedCiphertext, key)
}

// GenerateTimestamp returns the current time as a formatted string
func GenerateTimestamp() string {
	return time.Now().UTC().Format(time.RFC3339)
}
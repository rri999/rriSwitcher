// Package backupcrypt protects a rriSwitcher backup with a password.
//
// Layout: magic | salt (16) | nonce (12) | AES-256-GCM ciphertext. The key comes
// from PBKDF2-HMAC-SHA256. The magic string is authenticated as additional data,
// so changing it makes the file fail to open.
package backupcrypt

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"errors"
)

const (
	magic      = "RELAISENC1\n"
	saltSize   = 16
	nonceSize  = 12
	iterations = 600_000
	keySize    = 32
	// MaxSize keeps a damaged header from asking for absurd allocations.
	MaxSize = 1 << 30
)

// ErrPassword is returned when the password is wrong or the file was altered.
var ErrPassword = errors.New("Mot de passe incorrect, ou sauvegarde altérée.")

// IsEncrypted reports whether data starts with the encrypted-backup header.
func IsEncrypted(data []byte) bool { return bytes.HasPrefix(data, []byte(magic)) }

func gcm(password string, salt []byte) (cipher.AEAD, error) {
	key, err := pbkdf2.Key(sha256.New, password, salt, iterations, keySize)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// Encrypt seals plain with password. An empty password is refused.
func Encrypt(plain []byte, password string) ([]byte, error) {
	if password == "" {
		return nil, errors.New("Le mot de passe est vide.")
	}
	salt := make([]byte, saltSize)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	aead, err := gcm(password, salt)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, nonceSize)
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	out := make([]byte, 0, len(magic)+saltSize+nonceSize+len(plain)+aead.Overhead())
	out = append(out, magic...)
	out = append(out, salt...)
	out = append(out, nonce...)
	return aead.Seal(out, nonce, plain, []byte(magic)), nil
}

// Decrypt opens data produced by Encrypt.
func Decrypt(data []byte, password string) ([]byte, error) {
	if !IsEncrypted(data) || len(data) < len(magic)+saltSize+nonceSize+16 || len(data) > MaxSize {
		return nil, errors.New("Ce fichier n’est pas une sauvegarde rriSwitcher chiffrée valide.")
	}
	rest := data[len(magic):]
	salt, rest := rest[:saltSize], rest[saltSize:]
	nonce, sealed := rest[:nonceSize], rest[nonceSize:]
	aead, err := gcm(password, salt)
	if err != nil {
		return nil, err
	}
	plain, err := aead.Open(nil, nonce, sealed, []byte(magic))
	if err != nil {
		return nil, ErrPassword
	}
	return plain, nil
}

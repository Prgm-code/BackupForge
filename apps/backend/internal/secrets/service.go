package secrets

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"time"

	"backup-forge-orchestrator/internal/db"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Service struct {
	DB  *gorm.DB
	Key string
}

func (s Service) Store(name, kind, plaintext string) (string, error) {
	aead, err := s.aead()
	if err != nil {
		return "", err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	now := time.Now().UTC()
	sec := db.Secret{
		ID:         uuid.NewString(),
		Name:       name,
		Kind:       kind,
		Ciphertext: aead.Seal(nil, nonce, []byte(plaintext), nil),
		Nonce:      nonce,
		KeyVersion: 1,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := s.DB.Create(&sec).Error; err != nil {
		return "", err
	}
	return sec.ID, nil
}

func (s Service) Resolve(id string) (string, error) {
	var sec db.Secret
	if err := s.DB.First(&sec, "id = ?", id).Error; err != nil {
		return "", err
	}
	aead, err := s.aead()
	if err != nil {
		return "", err
	}
	pt, err := aead.Open(nil, sec.Nonce, sec.Ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("decrypt secret: %w", err)
	}
	return string(pt), nil
}

func (s Service) aead() (cipher.AEAD, error) {
	raw, err := base64.StdEncoding.DecodeString(s.Key)
	if err != nil || len(raw) != 32 {
		return nil, fmt.Errorf("SECRETS_ENCRYPTION_KEY must be base64 encoded 32 bytes")
	}
	block, err := aes.NewCipher(raw)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

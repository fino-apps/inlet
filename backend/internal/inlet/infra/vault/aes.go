package vault

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"errors"

	"github.com/fino-apps/inlet/backend/internal/inlet/domain/model"
)

type AESGCMVault struct {
	aead cipher.AEAD
}

func NewAESGCMVault(encodedKey string) (*AESGCMVault, error) {
	key, err := base64.StdEncoding.DecodeString(encodedKey)
	if err != nil || len(key) != 32 {
		return nil, errors.New("INLET_WEBDAV_CREDENTIAL_KEY must encode 32 bytes")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, err
	}

	return &AESGCMVault{
		aead: aead,
	}, nil
}

func (v *AESGCMVault) Seal(plaintext, aad []byte) []byte {
	// #nosec G407 -- cipher.NewGCMWithRandomNonce generates the nonce internally and requires nil.
	return v.aead.Seal(nil, nil, plaintext, aad)
}

func (v *AESGCMVault) Open(ciphertext, aad []byte) ([]byte, error) {
	if len(ciphertext) == 0 {
		return nil, model.ErrSecretKeyInvalid
	}

	plain, err := v.aead.Open(nil, nil, ciphertext, aad)
	if err != nil {
		return nil, model.ErrSecretKeyInvalid
	}
	return plain, nil
}

package openapisdk

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"
)

// Sign creates a Base64-encoded SHA256withRSA signature for exact content bytes.
func Sign(content []byte, privateKey *rsa.PrivateKey) (string, error) {
	if content == nil {
		return "", errors.New("content must not be nil")
	}
	if privateKey == nil {
		return "", errors.New("privateKey must not be nil")
	}
	digest := sha256.Sum256(content)
	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, digest[:])
	if err != nil {
		return "", fmt.Errorf("content could not be signed with SHA256withRSA: %w", err)
	}
	return base64.StdEncoding.EncodeToString(signature), nil
}

// Verify checks a Base64-encoded SHA256withRSA signature against exact content bytes.
func Verify(content []byte, signature string, publicKey *rsa.PublicKey) bool {
	if content == nil || publicKey == nil || strings.TrimSpace(signature) == "" {
		return false
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(signature))
	if err != nil {
		return false
	}
	digest := sha256.Sum256(content)
	return rsa.VerifyPKCS1v15(publicKey, crypto.SHA256, digest[:], decoded) == nil
}

// SignCanonicalJSON serializes value with CanonicalSignatureJSON, then signs its UTF-8 bytes.
func SignCanonicalJSON(value any, privateKey *rsa.PrivateKey) (string, error) {
	content, err := CanonicalSignatureJSON(value)
	if err != nil {
		return "", err
	}
	return Sign(content, privateKey)
}

// ReadPublicKey decodes an X.509 SubjectPublicKeyInfo or PKCS#1 RSA public-key PEM.
func ReadPublicKey(publicKeyPEM string) (*rsa.PublicKey, error) {
	der, err := decodePEM(publicKeyPEM, "PUBLIC KEY", "RSA PUBLIC KEY")
	if err != nil {
		return nil, fmt.Errorf("invalid RSA public key PEM: %w", err)
	}
	if key, parseErr := x509.ParsePKIXPublicKey(der); parseErr == nil {
		publicKey, ok := key.(*rsa.PublicKey)
		if !ok {
			return nil, errors.New("PEM public key is not an RSA public key")
		}
		return publicKey, nil
	}
	publicKey, parseErr := x509.ParsePKCS1PublicKey(der)
	if parseErr != nil {
		return nil, fmt.Errorf("PEM public key is neither X.509 nor PKCS#1 RSA: %w", parseErr)
	}
	return publicKey, nil
}

// ReadPrivateKey decodes a PKCS#8 or PKCS#1 RSA private-key PEM.
func ReadPrivateKey(privateKeyPEM string) (*rsa.PrivateKey, error) {
	der, err := decodePEM(privateKeyPEM, "PRIVATE KEY", "RSA PRIVATE KEY")
	if err != nil {
		return nil, fmt.Errorf("invalid RSA private key PEM: %w", err)
	}
	if key, parseErr := x509.ParsePKCS8PrivateKey(der); parseErr == nil {
		privateKey, ok := key.(*rsa.PrivateKey)
		if !ok {
			return nil, errors.New("PEM private key is not an RSA private key")
		}
		return privateKey, nil
	}
	privateKey, parseErr := x509.ParsePKCS1PrivateKey(der)
	if parseErr != nil {
		return nil, fmt.Errorf("PEM private key is neither PKCS#8 nor PKCS#1 RSA: %w", parseErr)
	}
	return privateKey, nil
}

func decodePEM(value string, blockTypes ...string) ([]byte, error) {
	block, rest := pem.Decode([]byte(value))
	if block == nil {
		return nil, errors.New("PEM block is missing")
	}
	if len(strings.TrimSpace(string(rest))) != 0 {
		return nil, errors.New("unexpected data after PEM block")
	}
	for _, blockType := range blockTypes {
		if block.Type == blockType {
			return block.Bytes, nil
		}
	}
	return nil, fmt.Errorf("unexpected PEM block type %q", block.Type)
}

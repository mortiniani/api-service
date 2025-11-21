package helpers

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

func GenerateRSAKeyPair() (string, string, error) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return "", "", err
	}

	privatePEM := &pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(privateKey)}
	privateKeyBytes := pem.EncodeToMemory(privatePEM)
	privateKeyString := string(privateKeyBytes)

	publicKeyBytes := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	publicPEM := &pem.Block{Type: "RSA PUBLIC KEY", Bytes: publicKeyBytes}
	publicKeyString := string(pem.EncodeToMemory(publicPEM))

	return privateKeyString, publicKeyString, nil
}

func SaveFile(filename string, contents string) error {
	dir := filepath.Dir(filename)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		err := os.MkdirAll(dir, os.ModePerm)
		if err != nil {
			return err
		}
	}

	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.WriteString(contents)
	if err != nil {
		return err
	}

	return f.Close()
}

func LoadFile(filename string) (string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return "", err
	}

	return string(data), nil
}

func IsEmpty(s string) bool {
	return s == ""
}

func IsValidEmail(email string) bool {
	return len(email) > 0 && len(email) <= 254
}

func IsFileExists(filename string) bool {
	_, err := os.Stat(filename)
	return !os.IsNotExist(err)
}
package devices

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/netip"
	"strings"
	"time"
	"unicode"
)

var (
	ErrCredentialKey = errors.New("cifrado RESTCONF no configurado")
	ErrCredentials   = errors.New("vuelve a configurar las credenciales RESTCONF")
	ErrRESTCONFUser  = errors.New("usuario RESTCONF obligatorio para guardar la contraseña")
)

type RESTCONFInput struct {
	Port        *int    `json:"port"`
	Username    *string `json:"username"`
	Password    string  `json:"password"`
	InsecureTLS *bool   `json:"insecureTls"`
}

type RESTCONF struct {
	Port                  int    `json:"port"`
	Username              string `json:"username,omitempty"`
	InsecureTLS           bool   `json:"insecureTls"`
	CredentialsConfigured bool   `json:"credentialsConfigured"`
}

type ProbeTarget struct {
	DeviceID     int64
	UpdatedAt    time.Time
	Host, Method string
	RESTCONF     RESTCONF
	Ciphertext   []byte `json:"-"`
}

type ProbeTargets interface {
	ProbeTarget(context.Context, int64) (ProbeTarget, error)
}

func validateRESTCONF(input *RESTCONFInput) error {
	if input.Port != nil && (*input.Port < 1 || *input.Port > 65535) {
		return errors.New("el puerto RESTCONF debe estar entre 1 y 65535")
	}
	if input.Username != nil {
		username := strings.TrimSpace(*input.Username)
		if len(username) > 255 || strings.ContainsRune(username, ':') || strings.ContainsFunc(username, unicode.IsControl) {
			return errors.New("usuario RESTCONF inválido")
		}
		input.Username = &username
	}
	if len(input.Password) > 1024 || strings.ContainsFunc(input.Password, unicode.IsControl) {
		return errors.New("contraseña RESTCONF inválida")
	}
	return nil
}

const envelope = "MRRCv1:\x00"
const CredentialHeaderSize = len(envelope) + sha256.Size
const CredentialMinimumSize = CredentialHeaderSize + 12 + 16 + 1

type CredentialCipher struct{ aead cipher.AEAD }

func NewCredentialCipher(keyBase64 string) (*CredentialCipher, error) {
	if keyBase64 == "" {
		return nil, nil
	}
	key, err := base64.StdEncoding.Strict().DecodeString(keyBase64)
	if err != nil || len(key) != 32 {
		return nil, errors.New("RESTCONF_ENCRYPTION_KEY debe contener 32 bytes codificados en Base64")
	}
	defer clear(key)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &CredentialCipher{aead: aead}, nil
}

func credentialHeader(host string, settings RESTCONF) []byte {
	host = strings.ToLower(host)
	if ip, err := netip.ParseAddr(host); err == nil {
		host = ip.Unmap().String()
	}
	binding := sha256.Sum256([]byte(fmt.Sprintf("%s\x00%d\x00%s", host, settings.Port, settings.Username)))
	return append([]byte(envelope), binding[:]...)
}

func CredentialMatches(header []byte, host string, settings RESTCONF) bool {
	return len(header) >= CredentialHeaderSize && string(header[:CredentialHeaderSize]) == string(credentialHeader(host, settings))
}

func (cc *CredentialCipher) Encrypt(host string, settings RESTCONF, password string) ([]byte, error) {
	if cc == nil {
		return nil, ErrCredentialKey
	}
	if settings.Username == "" {
		return nil, ErrRESTCONFUser
	}
	if password == "" {
		return nil, ErrCredentials
	}
	header := credentialHeader(host, settings)
	nonce := make([]byte, cc.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	result := append([]byte{}, header...)
	result = append(result, nonce...)
	return cc.aead.Seal(result, nonce, []byte(password), header), nil
}

func (cc *CredentialCipher) Decrypt(host string, settings RESTCONF, encrypted []byte) (string, error) {
	// Recognize the current binding before invoking GCM. Recovered opaque values are never opened.
	if len(encrypted) < CredentialMinimumSize || !CredentialMatches(encrypted, host, settings) {
		return "", ErrCredentials
	}
	if cc == nil {
		return "", ErrCredentialKey
	}
	header := encrypted[:CredentialHeaderSize]
	end := CredentialHeaderSize + cc.aead.NonceSize()
	plaintext, err := cc.aead.Open(nil, encrypted[CredentialHeaderSize:end], encrypted[end:], header)
	if err != nil {
		return "", ErrCredentials
	}
	defer clear(plaintext)
	return string(plaintext), nil
}

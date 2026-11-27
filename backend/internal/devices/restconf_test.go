package devices

import (
	"bytes"
	"encoding/base64"
	"errors"
	"testing"
)

func TestRESTCONFCredentialEnvelope(t *testing.T) {
	key := func(value byte) string { return base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{value}, 32)) }
	cipher, err := NewCredentialCipher(key(1))
	if err != nil {
		t.Fatal(err)
	}
	wrong, err := NewCredentialCipher(key(2))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewCredentialCipher("invalid"); err == nil {
		t.Fatal("accepted invalid key")
	}
	settings := RESTCONF{Port: 443, Username: "fixture"}
	host := "fixture.example.test"
	const password = "fixture-password"
	first, err := cipher.Encrypt(host, settings, password)
	if err != nil {
		t.Fatal(err)
	}
	second, err := cipher.Encrypt(host, settings, password)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(first, second) || bytes.Contains(first, []byte(password)) || !CredentialMatches(first, host, settings) {
		t.Fatal("credential envelope or nonce invalid")
	}
	if decrypted, err := cipher.Decrypt(host, settings, first); err != nil || decrypted != password {
		t.Fatal("credential did not roundtrip")
	}
	if _, err := wrong.Decrypt(host, settings, first); !errors.Is(err, ErrCredentials) {
		t.Fatal("wrong key authenticated")
	}
	if _, err := cipher.Decrypt("other.example.test", settings, first); !errors.Is(err, ErrCredentials) {
		t.Fatal("wrong destination authenticated")
	}
	if _, err := (*CredentialCipher)(nil).Decrypt(host, settings, []byte("legacy")); !errors.Is(err, ErrCredentials) {
		t.Fatal("legacy credential was treated as current")
	}
	first[len(first)-1] ^= 1
	if _, err := cipher.Decrypt(host, settings, first); !errors.Is(err, ErrCredentials) {
		t.Fatal("tampering authenticated")
	}
}

func TestValidateRESTCONF(t *testing.T) {
	input := Input{Nombre: "Fixture", IP: "192.0.2.20", Tipo: "router", Metodo: "restconf"}
	for _, port := range []int{0, 65536, -1} {
		input.RESTCONF = &RESTCONFInput{Port: &port}
		if err := Validate(&input); err == nil {
			t.Fatalf("accepted port %d", port)
		}
	}
	port := 8443
	username := " configured "
	input.RESTCONF = &RESTCONFInput{Port: &port, Username: &username}
	if err := Validate(&input); err != nil || *input.RESTCONF.Username != "configured" {
		t.Fatal("rejected valid configuration")
	}
	input.Metodo = "ping"
	if err := Validate(&input); err == nil {
		t.Fatal("allowed a RESTCONF configuration on a Ping device")
	}
}

package backupcrypt

import (
	"bytes"
	"errors"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	plain := []byte("sessions de connexion")
	sealed, err := Encrypt(plain, "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if !IsEncrypted(sealed) || bytes.Contains(sealed, plain) {
		t.Fatal("le contenu doit être chiffré et reconnaissable")
	}
	got, err := Decrypt(sealed, "correct horse")
	if err != nil || !bytes.Equal(got, plain) {
		t.Fatalf("lecture impossible : %v", err)
	}
}

func TestWrongPasswordAndTampering(t *testing.T) {
	sealed, _ := Encrypt([]byte("données"), "secret")
	if _, err := Decrypt(sealed, "autre"); !errors.Is(err, ErrPassword) {
		t.Fatalf("mauvais mot de passe : %v", err)
	}
	for _, index := range []int{0, len(magic) + 3, len(sealed) - 1} {
		copyOf := append([]byte(nil), sealed...)
		copyOf[index] ^= 1
		if _, err := Decrypt(copyOf, "secret"); err == nil {
			t.Fatalf("l’altération de l’octet %d n’a pas été détectée", index)
		}
	}
}

func TestRefusals(t *testing.T) {
	if _, err := Encrypt([]byte("x"), ""); err == nil {
		t.Fatal("un mot de passe vide doit être refusé")
	}
	if IsEncrypted([]byte("PK\x03\x04")) {
		t.Fatal("un zip n’est pas chiffré")
	}
	if _, err := Decrypt([]byte(magic+"court"), "x"); err == nil {
		t.Fatal("un fichier tronqué doit être refusé")
	}
}

func TestSaltIsRandom(t *testing.T) {
	a, _ := Encrypt([]byte("x"), "p")
	b, _ := Encrypt([]byte("x"), "p")
	if bytes.Equal(a, b) {
		t.Fatal("deux chiffrements identiques")
	}
}

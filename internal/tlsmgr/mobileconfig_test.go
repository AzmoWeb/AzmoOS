package tlsmgr

import (
	"bytes"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"encoding/xml"
	"io"
	"strings"
	"testing"
)

func TestMobileConfig(t *testing.T) {
	m := New(t.TempDir())
	cfg, err := m.MobileConfig("azmoos")
	if err != nil {
		t.Fatal(err)
	}
	// XML bien formé.
	dec := xml.NewDecoder(bytes.NewReader(cfg))
	dec.Strict = false
	var data string
	inData := false
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("XML invalide : %v", err)
		}
		switch v := tok.(type) {
		case xml.StartElement:
			inData = v.Name.Local == "data"
		case xml.CharData:
			if inData {
				data += string(v)
			}
		case xml.EndElement:
			inData = false
		}
	}
	der, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(data), ""))
	if err != nil {
		t.Fatalf("certificat mal encodé : %v", err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil || !cert.IsCA {
		t.Fatalf("le profil doit contenir l'autorité : %v", err)
	}
	p, _ := m.CAPEM()
	block, _ := pem.Decode(p)
	if !bytes.Equal(block.Bytes, der) {
		t.Fatal("le profil ne contient pas le certificat du Pi")
	}
	if !bytes.Contains(cfg, []byte("com.apple.security.root")) {
		t.Fatal("type de charge utile manquant")
	}
	// Même Pi, même identifiant : une réinstallation remplace l'ancien profil.
	again, _ := m.MobileConfig("azmoos")
	if !bytes.Equal(cfg, again) {
		t.Fatal("le profil doit être stable")
	}
}

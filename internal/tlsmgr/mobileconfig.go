package tlsmgr

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"html"
	"strings"
)

// uuidFrom fabrique un UUID stable à partir d'une graine (même profil = même identifiant,
// pour qu'une réinstallation remplace l'ancien profil au lieu de s'ajouter à côté).
func uuidFrom(seed string) string {
	h := sha256.Sum256([]byte(seed))
	h[6] = (h[6] & 0x0f) | 0x50 // version 5
	h[8] = (h[8] & 0x3f) | 0x80
	return fmt.Sprintf("%X-%X-%X-%X-%X", h[0:4], h[4:6], h[6:8], h[8:10], h[10:16])
}

// MobileConfig renvoie un profil de configuration Apple (iPhone, iPad, Mac) qui
// installe l'autorité de certification du Pi. iOS reconnaît ce format bien mieux
// qu'un simple fichier .crt.
func (m *Manager) MobileConfig(host string) ([]byte, error) {
	pemBytes, err := m.CAPEM()
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, errors.New("certificat de l'autorité illisible")
	}
	sum := sha256.Sum256(block.Bytes)
	seed := fmt.Sprintf("%x", sum)
	b64 := base64.StdEncoding.EncodeToString(block.Bytes)
	var lines []string
	for len(b64) > 64 {
		lines = append(lines, b64[:64])
		b64 = b64[64:]
	}
	lines = append(lines, b64)
	name := html.EscapeString("Azmo OS — " + host)
	id := "os.azmo.ca." + strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' {
			return r
		}
		return '-'
	}, host)
	return []byte(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>PayloadContent</key>
	<array>
		<dict>
			<key>PayloadCertificateFileName</key>
			<string>azmoos-` + html.EscapeString(host) + `.cer</string>
			<key>PayloadContent</key>
			<data>
			` + strings.Join(lines, "\n\t\t\t") + `
			</data>
			<key>PayloadDescription</key>
			<string>Autorité de certification locale d'Azmo OS (limitée à ton réseau local).</string>
			<key>PayloadDisplayName</key>
			<string>` + name + `</string>
			<key>PayloadIdentifier</key>
			<string>` + id + `.cert</string>
			<key>PayloadType</key>
			<string>com.apple.security.root</string>
			<key>PayloadUUID</key>
			<string>` + uuidFrom(seed+"cert") + `</string>
			<key>PayloadVersion</key>
			<integer>1</integer>
		</dict>
	</array>
	<key>PayloadDescription</key>
	<string>Permet d'ouvrir l'interface de ton Pi en HTTPS sans avertissement.</string>
	<key>PayloadDisplayName</key>
	<string>` + name + `</string>
	<key>PayloadIdentifier</key>
	<string>` + id + `</string>
	<key>PayloadOrganization</key>
	<string>Azmo OS</string>
	<key>PayloadRemovalDisallowed</key>
	<false/>
	<key>PayloadType</key>
	<string>Configuration</string>
	<key>PayloadUUID</key>
	<string>` + uuidFrom(seed+"profile") + `</string>
	<key>PayloadVersion</key>
	<integer>1</integer>
</dict>
</plist>
`), nil
}

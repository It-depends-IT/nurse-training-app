package harness

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"testing"

	"github.com/fxamacker/cbor/v2"
)

const (
	flagUserPresent  = 0x01
	flagUserVerified = 0x04
	flagAttested     = 0x40
)

var b64url = base64.RawURLEncoding

type Authenticator struct {
	RPID   string
	Origin string

	key          *ecdsa.PrivateKey
	CredentialID []byte
	UserHandle   []byte
	SignCount    uint32
}

func NewAuthenticator(t testing.TB) *Authenticator {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate passkey: %v", err)
	}
	id := make([]byte, 32)
	_, _ = rand.Read(id)
	return &Authenticator{RPID: "localhost", Origin: Origin, key: key, CredentialID: id}
}

// Register answers the options of /passkeys/register/begin with a new credential.
func (a *Authenticator) Register(t testing.TB, options Object) Object {
	t.Helper()
	publicKey := options.Obj("publicKey")
	if rp := publicKey.Obj("rp").Str("id"); rp != a.RPID {
		t.Fatalf("registration options are for RP %q, the authenticator is for %q", rp, a.RPID)
	}
	userHandle, err := b64url.DecodeString(publicKey.Obj("user").Str("id"))
	if err != nil {
		t.Fatalf("decode user id: %v", err)
	}
	a.UserHandle = userHandle

	clientData := a.clientData(t, "webauthn.create", publicKey.Str("challenge"))

	x, y := a.key.X.FillBytes(make([]byte, 32)), a.key.Y.FillBytes(make([]byte, 32))
	coseKey, err := cbor.Marshal(map[int]any{1: 2, 3: -7, -1: 1, -2: x, -3: y})
	if err != nil {
		t.Fatalf("encode public key: %v", err)
	}

	authData := a.authData(flagUserPresent | flagUserVerified | flagAttested)
	authData = append(authData, make([]byte, 16)...) // AAGUID
	authData = binary.BigEndian.AppendUint16(authData, uint16(len(a.CredentialID)))
	authData = append(authData, a.CredentialID...)
	authData = append(authData, coseKey...)

	attestation, err := cbor.Marshal(map[string]any{"fmt": "none", "attStmt": map[string]any{}, "authData": authData})
	if err != nil {
		t.Fatalf("encode attestation: %v", err)
	}

	return Object{
		"id":    b64url.EncodeToString(a.CredentialID),
		"rawId": b64url.EncodeToString(a.CredentialID),
		"type":  "public-key",
		"response": Object{
			"clientDataJSON":    b64url.EncodeToString(clientData),
			"attestationObject": b64url.EncodeToString(attestation),
			"transports":        []string{"internal"},
		},
		"clientExtensionResults":  Object{},
		"authenticatorAttachment": "platform",
	}
}

// Login answers the options of /passkey/login with an assertion. Every login increases
// the signature counter, like a real authenticator.
func (a *Authenticator) Login(t testing.TB, options Object) Object {
	t.Helper()
	publicKey := options.Obj("publicKey")
	a.SignCount++

	clientData := a.clientData(t, "webauthn.get", publicKey.Str("challenge"))
	authData := a.authData(flagUserPresent | flagUserVerified)

	clientDataHash := sha256.Sum256(clientData)
	digest := sha256.Sum256(append(append([]byte{}, authData...), clientDataHash[:]...))
	signature, err := ecdsa.SignASN1(rand.Reader, a.key, digest[:])
	if err != nil {
		t.Fatalf("sign assertion: %v", err)
	}

	return Object{
		"id":    b64url.EncodeToString(a.CredentialID),
		"rawId": b64url.EncodeToString(a.CredentialID),
		"type":  "public-key",
		"response": Object{
			"clientDataJSON":    b64url.EncodeToString(clientData),
			"authenticatorData": b64url.EncodeToString(authData),
			"signature":         b64url.EncodeToString(signature),
			"userHandle":        b64url.EncodeToString(a.UserHandle),
		},
		"clientExtensionResults":  Object{},
		"authenticatorAttachment": "platform",
	}
}

func (a *Authenticator) clientData(t testing.TB, ceremony, challenge string) []byte {
	t.Helper()
	data, err := json.Marshal(map[string]any{
		"type":        ceremony,
		"challenge":   challenge,
		"origin":      a.Origin,
		"crossOrigin": false,
	})
	if err != nil {
		t.Fatalf("encode client data: %v", err)
	}
	return data
}

func (a *Authenticator) authData(flags byte) []byte {
	rpIdHash := sha256.Sum256([]byte(a.RPID))
	data := append(rpIdHash[:], flags)
	return binary.BigEndian.AppendUint32(data, a.SignCount)
}

package roborock

import (
	"bytes"
	"strings"
	"testing"
)

// localKey is 32 bytes so it is a valid AES-256 key for the A01/B01 families
// and a valid derivation input for 1.0 and L01.
const localKey = "abcdefghijklmnopqrstuvwxyz012345"

func testMessage(version string) *Message {
	return &Message{
		Version:   version,
		Seq:       7,
		Random:    0x01020304,
		Timestamp: 1700000000,
		Protocol:  ProtoRPCRequest,
	}
}

// TestPayloadCodecRoundTrip pins the payload encryption every local command
// depends on. A silent break here means the CLI speaks garbage to the vacuum.
func TestPayloadCodecRoundTrip(t *testing.T) {
	plain := []byte(`{"method":"get_status","params":[],"id":1}`)
	keys := codecKeys{localKey: localKey, connectNonce: 0x11223344, ackNonce: 0x55667788}

	for _, version := range []string{VersionV1, "A01", "B01", VersionL01} {
		t.Run(version, func(t *testing.T) {
			m := testMessage(version)
			m.Payload = plain

			sealed, err := encryptPayload(m, keys)
			if err != nil {
				t.Fatalf("encrypt: %v", err)
			}
			if bytes.Equal(sealed, plain) {
				t.Fatal("payload came back unencrypted")
			}
			got, err := decryptPayload(sealed, keys, testMessage(version))
			if err != nil {
				t.Fatalf("decrypt: %v", err)
			}
			if !bytes.Equal(got, plain) {
				t.Errorf("round trip returned %q, want %q", got, plain)
			}
		})
	}
}

// TestPayloadCodecRejectsWrongKey checks that a wrong key fails loudly. A
// decoder that returns garbage instead of an error would corrupt every reply.
func TestPayloadCodecRejectsWrongKey(t *testing.T) {
	plain := []byte(`{"ok":true}`)
	keys := codecKeys{localKey: localKey, connectNonce: 1, ackNonce: 2}
	wrong := codecKeys{localKey: strings.Repeat("z", len(localKey)), connectNonce: 1, ackNonce: 2}

	for _, version := range []string{VersionV1, "A01", "B01", VersionL01} {
		t.Run(version, func(t *testing.T) {
			m := testMessage(version)
			m.Payload = plain

			sealed, err := encryptPayload(m, keys)
			if err != nil {
				t.Fatalf("encrypt: %v", err)
			}
			if _, err := decryptPayload(sealed, wrong, testMessage(version)); err == nil {
				t.Error("wrong key decrypted without an error")
			}
		})
	}
}

// TestEncryptPayloadRejectsUnknownVersion checks the frame version gate, since
// a typo in a version string would otherwise silently skip encryption.
func TestEncryptPayloadRejectsUnknownVersion(t *testing.T) {
	m := testMessage("9.9")
	m.Payload = []byte("x")
	if _, err := encryptPayload(m, codecKeys{localKey: localKey}); err == nil {
		t.Fatal("unknown protocol version accepted")
	}
}

// TestEncodeTimestampKnownVector locks the timestamp scramble, which every key
// derivation depends on.
func TestEncodeTimestampKnownVector(t *testing.T) {
	// 1700000000 = 0x6553f100; the fixed reorder picks indexes 5,6,3,7,1,2,0,4.
	if got, want := encodeTimestamp(1700000000), "1030556f"; got != want {
		t.Errorf("encodeTimestamp = %q, want %q", got, want)
	}
}

package winrm

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"
)

// signature is the size of the signature of a fake wrap token.
const signature = 60

// fakeWrap and fakeUnwrap stand in for the security context, the message is only inverted.
func fakeWrap(message []byte) ([]byte, error) {
	return append(bytes.Repeat([]byte("S"), signature), invert(message)...), nil
}

func fakeUnwrap(token []byte) ([]byte, error) {
	message, ok := bytes.CutPrefix(token, bytes.Repeat([]byte("S"), signature))
	if !ok {
		return nil, errors.New("invalid token")
	}
	return invert(message), nil
}

func invert(b []byte) []byte {
	out := make([]byte, len(b))
	for i := range b {
		out[i] = b[i] ^ 0xff
	}
	return out
}

func (suite *WinRMUnitTestSuite) TestEncryptMessage() {
	// The encrypted data may contain the boundary.
	message := append([]byte("<s:Envelope/>"), invert([]byte("\r\n"+payloadHeader+endBoundary))...)
	body, err := encryptMessage(fakeWrap, message)
	suite.Require().NoError(err)

	suite.Run("should use the format of MS-WSMV", func() {
		token, _ := fakeWrap(message)
		want := "--Encrypted Boundary\r\n" +
			"\tContent-Type: application/HTTP-SPNEGO-session-encrypted\r\n" +
			"\tOriginalContent: type=application/soap+xml;charset=UTF-8;Length=" + "102\r\n" +
			"--Encrypted Boundary\r\n" +
			"\tContent-Type: application/octet-stream\r\n" +
			string(binary.LittleEndian.AppendUint32(nil, signature)) + string(token) +
			"--Encrypted Boundary--\r\n"
		suite.Equal(want, string(body))
	})

	suite.Run("should decrypt the message", func() {
		plain, err := decryptMessage(fakeUnwrap, body)
		suite.NoError(err)
		suite.Equal(message, plain)
	})

	suite.Run("should reject invalid bodies", func() {
		replace := func(old, new string) []byte { return bytes.Replace(body, []byte(old), []byte(new), 1) }
		data := bytes.Index(body, []byte(payloadHeader)) + len(payloadHeader)
		wrongSignature := bytes.Clone(body)
		wrongSignature[data]++

		for name, invalid := range map[string][]byte{
			"empty":                  nil,
			"plain text":             []byte("<s:Envelope/>"),
			"truncated":              body[:len(body)-len(endBoundary)-1],
			"no end boundary":        body[:len(body)-len(endBoundary)],
			"no payload":             append(bytes.Clone(body[:data]), endBoundary...),
			"trailing data":          append(bytes.Clone(body), 'x'),
			"other protocol":         replace("SPNEGO", "CredSSP"),
			"wrong length":           replace("Length=102", "Length=101"),
			"negative length":        replace("Length=102", "Length=-1"),
			"no length":              replace("Length=102", "Length="),
			"wrong signature length": wrongSignature,
		} {
			_, err := decryptMessage(fakeUnwrap, invalid)
			suite.Error(err, name)
		}
	})

	suite.Run("should check the content type", func() {
		suite.True(isEncrypted(encryptedContentType))
		suite.False(isEncrypted(soapContentType))
		suite.False(isEncrypted(""))
		suite.False(isEncrypted(`multipart/encrypted;protocol="other"`))
	})
}

func FuzzDecryptMessage(f *testing.F) {
	body, err := encryptMessage(fakeWrap, []byte("<s:Envelope/>"))
	if err != nil {
		f.Fatal(err)
	}
	f.Add(body)

	f.Fuzz(func(_ *testing.T, body []byte) {
		_, _ = decryptMessage(fakeUnwrap, body)
	})
}

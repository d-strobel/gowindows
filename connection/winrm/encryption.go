package winrm

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"mime"
	"strconv"
)

// Message encryption of MS-WSMV section 2.2.9.1: a MIME like body with a header part and the
// encrypted SOAP message. Kerberos and NTLM use the same SPNEGO protocol name.
const (
	encryptionProtocol   = "application/HTTP-SPNEGO-session-encrypted"
	encryptedContentType = `multipart/encrypted;protocol="` + encryptionProtocol + `";boundary="Encrypted Boundary"`

	boundary      = "--Encrypted Boundary\r\n"
	endBoundary   = "--Encrypted Boundary--\r\n"
	partHeader    = "\tContent-Type: " + encryptionProtocol + "\r\n\tOriginalContent: type=" + soapContentType + ";charset=UTF-8;Length="
	payloadHeader = boundary + "\tContent-Type: application/octet-stream\r\n"
)

// encryptMessage wraps the message and returns the body of an encrypted request.
func encryptMessage(wrap func([]byte) ([]byte, error), message []byte) ([]byte, error) {
	token, err := wrap(message)
	if err != nil {
		return nil, err
	}

	body := []byte(boundary + partHeader + strconv.Itoa(len(message)) + "\r\n" + payloadHeader)
	// Length of the signature in front of the encrypted message.
	body = binary.LittleEndian.AppendUint32(body, uint32(len(token)-len(message))) //nolint:gosec // small constant
	body = append(body, token...)
	return append(body, endBoundary...), nil
}

// isEncrypted reports whether the content type belongs to an encrypted message.
func isEncrypted(contentType string) bool {
	mediaType, params, err := mime.ParseMediaType(contentType)
	return err == nil && mediaType == "multipart/encrypted" && params["protocol"] == encryptionProtocol
}

// decryptMessage returns the message of an encrypted response body.
// The encrypted data is binary and may contain the boundary, so the body must not be split at it.
func decryptMessage(unwrap func([]byte) ([]byte, error), body []byte) ([]byte, error) {
	invalid := errors.New("invalid encrypted message")

	rest, ok := bytes.CutPrefix(body, []byte(boundary+partHeader))
	if !ok {
		return nil, invalid
	}
	rest, ok = bytes.CutSuffix(rest, []byte(endBoundary))
	if !ok {
		return nil, invalid
	}
	lengthField, data, ok := bytes.Cut(rest, []byte("\r\n"+payloadHeader))
	if !ok || len(data) < 4 {
		return nil, invalid
	}
	length, err := strconv.Atoi(string(lengthField))
	if err != nil {
		return nil, invalid
	}

	signature, token := binary.LittleEndian.Uint32(data), data[4:]
	if int64(signature) != int64(len(token))-int64(length) {
		return nil, invalid
	}

	message, err := unwrap(token)
	if err != nil {
		return nil, err
	}
	if len(message) != length {
		return nil, fmt.Errorf("invalid encrypted message: length %d, expected %d", len(message), length)
	}
	return message, nil
}

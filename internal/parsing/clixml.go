package parsing

import (
	"encoding/xml"
	"errors"
	"fmt"
	"strings"
)

// clixml represents the structure for unmarshaling CLIXML.
// Xml only contains the error records (S="Error").
type clixml struct {
	Xml []string
}

// clixmlRecord represents a single <S> record of a CLIXML document.
// The S attribute is the stream, e.g. Error, warning, verbose or debug.
type clixmlRecord struct {
	Stream string `xml:"S,attr"`
	Value  string `xml:",chardata"`
}

// unmarshal unmarshals a CLIXML string to an XML object.
// Records of other streams than Error (warning, verbose, debug, ...) are dropped.
func (x *clixml) unmarshal(clixml string) error {
	// Remove CLIXML identifier
	clixml = strings.ReplaceAll(clixml, "#< CLIXML", "")

	// Unmarshal to XML
	var doc struct {
		Records []clixmlRecord `xml:"S"`
	}
	if err := xml.Unmarshal([]byte(clixml), &doc); err != nil {
		return err
	}

	x.Xml = []string{}
	for _, r := range doc.Records {
		if strings.EqualFold(r.Stream, "Error") {
			x.Xml = append(x.Xml, r.Value)
		}
	}

	return nil
}

// stringSlice removes all unnecessary characters and whitespaces from the XML document
// and returns a new string slice.
func (x *clixml) stringSlice() []string {
	result := make([]string, len(x.Xml))

	for i, v := range x.Xml {
		// Trim whitespaces
		s := strings.TrimSpace(v)

		// Remove specific characters
		s = strings.ReplaceAll(s, "_x000D__x000A_", "")

		// Handle line continuation
		if len(s) > 2 && s[0] == '+' {
			result[i] = fmt.Sprintf("\n%s", s[2:])
		} else {
			result[i] = s
		}
	}

	return result
}

// DecodeCLIXMLErr converts a CLIXML error string to a
// human-readable PowerShell error message.
// Only error records are returned; it returns an empty string if there are none.
func DecodeCLIXMLErr(text string) (string, error) {
	// Check if input string is a valid CLIXML document
	if !strings.Contains(text, "#< CLIXML") {
		return "", errors.New("parsing.DecodeCLIXMLErr: the input string is not a CLIXML error string")
	}

	clixml := &clixml{}

	// Unmarshal to XML
	if err := clixml.unmarshal(text); err != nil {
		return "", err
	}

	// Convert to string slice
	s := clixml.stringSlice()

	// Join new string slice
	return strings.Join(s, ""), nil
}

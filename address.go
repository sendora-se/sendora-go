package sendora

import (
	"encoding/json/jsontext"
	"fmt"
	"log/slog"
)

// Address is a mailbox that a message comes from or goes to: the address,
// and the name that a mail program shows beside it, if any.
type Address struct {
	// Email is the address, such as anna@example.com.
	Email string
	// Name is the name shown beside the address, such as Anna Svensson. Left
	// empty, the address goes alone.
	Name string
}

// MarshalJSONTo writes the address as the API takes it: the address alone
// when there is no name, and otherwise an object of the address and the
// name.
func (address Address) MarshalJSONTo(encoder *jsontext.Encoder) error {
	tokens := []jsontext.Token{jsontext.String(address.Email)}
	if address.Name != "" {
		tokens = []jsontext.Token{
			jsontext.BeginObject,
			jsontext.String("email"), jsontext.String(address.Email),
			jsontext.String("name"), jsontext.String(address.Name),
			jsontext.EndObject,
		}
	}

	for _, token := range tokens {
		err := encoder.WriteToken(token)
		if err != nil {
			return fmt.Errorf("writing an address: %w", err)
		}
	}

	return nil
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (address Address) Format(state fmt.State, verb rune) {
	address.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (address Address) LogValue() slog.Value {
	return address.shown().logValue()
}

func (address Address) shown() shown {
	return shown{typeName: "Address", fields: []field{
		fieldOf("Email", address.Email != ""),
		fieldOf("Name", address.Name != ""),
	}}
}

// Attachment is a file that goes with a message.
type Attachment struct {
	// Name is the file's name as the recipient sees it, such as kvitto.pdf.
	// Of a path, its last part counts.
	Name string `json:"name"`
	// Content is the file's bytes, such as those that os.ReadFile returns.
	// The SDK sends them in base64.
	Content []byte `json:"content"`
	// ContentType is the file's media type, such as application/pdf. Left
	// empty, it is application/octet-stream. Give a text file its charset, as
	// in text/plain; charset=iso-8859-1. Without one, Sendora labels a text
	// file utf-8 when its bytes are valid UTF-8. Sendora leaves out the
	// type's other parameters. A text/calendar file gets the method that
	// stands in the file.
	ContentType string `json:"contentType,omitzero"`
	// ContentID lets the HTML show the file with cid: and the id, as in
	// <img src="cid:logo">. A file whose id the HTML does not name goes as an
	// ordinary attachment.
	ContentID string `json:"contentId,omitzero"`
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (attachment Attachment) Format(state fmt.State, verb rune) {
	attachment.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (attachment Attachment) LogValue() slog.Value {
	return attachment.shown().logValue()
}

func (attachment Attachment) shown() shown {
	return shown{typeName: "Attachment", fields: []field{
		fieldOf("Name", attachment.Name != ""),
		fieldOf("Content", attachment.Content != nil),
		fieldOf("ContentType", attachment.ContentType != ""),
		fieldOf("ContentID", attachment.ContentID != ""),
	}}
}

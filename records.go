package sendora

import (
	"fmt"
	"log/slog"
	"time"
)

// MXRecord is an MX record that a domain needs at its DNS provider.
type MXRecord struct {
	// Type is the record's type, [MXRecordTypeMX].
	Type MXRecordType `json:"type"`
	// Host is the name to create the record under.
	Host string `json:"host"`
	// Value is the value that the record must hold, its priority and its
	// host.
	Value string `json:"value"`
	// Verified reports whether the checks find the record in place.
	Verified bool `json:"verified"`
	// VerifiedAt is when a check first found the record in place, in UTC, or
	// nil while none has.
	VerifiedAt *time.Time `json:"verifiedAt"`
}

// CNAMERecord is a CNAME record that a sending domain needs at its DNS
// provider.
type CNAMERecord struct {
	// Type is the record's type, [CNAMERecordTypeCNAME].
	Type CNAMERecordType `json:"type"`
	// Host is the name to create the record under.
	Host string `json:"host"`
	// Value is the name that the record must point at.
	Value string `json:"value"`
	// Verified reports whether the checks find the record in place.
	Verified bool `json:"verified"`
	// VerifiedAt is when a check first found the record in place, in UTC, or
	// nil while none has.
	VerifiedAt *time.Time `json:"verifiedAt"`
}

// TXTRecord is a TXT record that a domain needs at its DNS provider.
type TXTRecord struct {
	// Type is the record's type, [TXTRecordTypeTXT].
	Type TXTRecordType `json:"type"`
	// Host is the name to create the record under.
	Host string `json:"host"`
	// Value is the text that the record must hold.
	Value string `json:"value"`
	// Verified reports whether the checks find the record in place.
	Verified bool `json:"verified"`
	// VerifiedAt is when a check first found the record in place, in UTC, or
	// nil while none has.
	VerifiedAt *time.Time `json:"verifiedAt"`
}

// NewDKIMRecord is the TXT record of a new DKIM key, to add beside the record
// that is there.
type NewDKIMRecord struct {
	// Type is the record's type, [TXTRecordTypeTXT].
	Type TXTRecordType `json:"type"`
	// Host is the name to create the record under.
	Host string `json:"host"`
	// Value is the text that the record must hold.
	Value string `json:"value"`
	// CreatedAt is when the key was created, in UTC.
	CreatedAt time.Time `json:"createdAt"`
}

// OldDKIMRecord is the TXT record that an earlier DKIM key left.
type OldDKIMRecord struct {
	// Type is the record's type, [TXTRecordTypeTXT].
	Type TXTRecordType `json:"type"`
	// Host is the name that the record is under.
	Host string `json:"host"`
	// KeepUntil is the time after which to remove the record, in UTC. Mail
	// signed with the key may still be on its way until then.
	KeepUntil time.Time `json:"keepUntil"`
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (record MXRecord) Format(state fmt.State, verb rune) {
	record.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (record MXRecord) LogValue() slog.Value {
	return record.shown().logValue()
}

func (record MXRecord) shown() shown {
	return shown{typeName: "MXRecord", fields: []field{
		fieldOf("Type", record.Type != ""),
		fieldOf("Host", record.Host != ""),
		fieldOf("Value", record.Value != ""),
		fieldOf("Verified", record.Verified),
		fieldOf("VerifiedAt", record.VerifiedAt != nil),
	}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (record CNAMERecord) Format(state fmt.State, verb rune) {
	record.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (record CNAMERecord) LogValue() slog.Value {
	return record.shown().logValue()
}

func (record CNAMERecord) shown() shown {
	return shown{typeName: "CNAMERecord", fields: []field{
		fieldOf("Type", record.Type != ""),
		fieldOf("Host", record.Host != ""),
		fieldOf("Value", record.Value != ""),
		fieldOf("Verified", record.Verified),
		fieldOf("VerifiedAt", record.VerifiedAt != nil),
	}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (record TXTRecord) Format(state fmt.State, verb rune) {
	record.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (record TXTRecord) LogValue() slog.Value {
	return record.shown().logValue()
}

func (record TXTRecord) shown() shown {
	return shown{typeName: "TXTRecord", fields: []field{
		fieldOf("Type", record.Type != ""),
		fieldOf("Host", record.Host != ""),
		fieldOf("Value", record.Value != ""),
		fieldOf("Verified", record.Verified),
		fieldOf("VerifiedAt", record.VerifiedAt != nil),
	}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (record NewDKIMRecord) Format(state fmt.State, verb rune) {
	record.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (record NewDKIMRecord) LogValue() slog.Value {
	return record.shown().logValue()
}

func (record NewDKIMRecord) shown() shown {
	return shown{typeName: "NewDKIMRecord", fields: []field{
		fieldOf("Type", record.Type != ""),
		fieldOf("Host", record.Host != ""),
		fieldOf("Value", record.Value != ""),
		fieldOf("CreatedAt", !record.CreatedAt.IsZero()),
	}}
}

// Format prints the type and the names of the fields set, never their
// values, under every verb.
func (record OldDKIMRecord) Format(state fmt.State, verb rune) {
	record.shown().format(state, verb)
}

// LogValue logs what Format prints, as a group.
func (record OldDKIMRecord) LogValue() slog.Value {
	return record.shown().logValue()
}

func (record OldDKIMRecord) shown() shown {
	return shown{typeName: "OldDKIMRecord", fields: []field{
		fieldOf("Type", record.Type != ""),
		fieldOf("Host", record.Host != ""),
		fieldOf("KeepUntil", !record.KeepUntil.IsZero()),
	}}
}

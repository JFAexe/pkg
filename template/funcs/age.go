package funcs

import (
	"bytes"
	"fmt"
	"io"

	"filippo.io/age"

	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/template"
)

var _ NamespaceInit[Age] = AgeInit

// AgeNamespace returns a function map exposing the [Age] namespace as "age".
func AgeNamespace() template.FuncMap {
	return template.FuncMap{
		"age": NamespaceVariadic(AgeInit),
	}
}

// AgeFunctions returns a function map binding every [Age] method under
// the "age" prefix.
func AgeFunctions() template.FuncMap {
	return NamespaceFunctions[Age]("age")
}

// AgeInit implements the "age" namespace dispatch: it encrypts the second
// argument for the recipient list in the first argument, see [Age.Encode].
func AgeInit(ns Age, args []any) (any, error) {
	switch len(args) {
	case 0, 1:
		return nil, fmt.Errorf("%w: expected recipients, value", ErrValueRequired)
	case 2:
		return ns.Encode(args[0], args[1])
	default:
		return nil, fmt.Errorf("%w: expected recipients, value", ErrTooManyArguments)
	}
}

// Age provides functions for encrypting and decrypting values with age.
//
// Calling the namespace with a recipient list and a value encrypts the value,
// the same as [Age.Encode].
//
// Signatures:
//
//	( recipients any, value any ) -> string
//
// Examples:
//
//	Age ( FileContent "recipients.txt" ) "secret" -> (binary age ciphertext)
type Age struct{}

// Encode encrypts the piped value for the given age recipients.
//
// Recipient is the contents of an age recipients file: one recipient per line,
// with empty lines and lines starting with "#" ignored. It may be provided as
// a string or any value converted to bytes.
//
// Post-quantum recipients are preferred; a file containing only classic
// X25519 recipients is accepted as a fallback. Mixing post-quantum and
// classic recipients is rejected by age.
//
// The result is binary age ciphertext.
//
// Signatures:
//
//	( recipients any, value any ) -> string
//
// Examples:
//
//	Age.Encode ( FileContent "recipients.txt" ) "secret" -> (binary age ciphertext)
func (Age) Encode(recipient, value any) (string, error) {
	var (
		recipients []age.Recipient
		err        error

		raw = convert.ToByteSlice(recipient)
	)

	if recipients, err = age.ParsePostQuantumRecipients(bytes.NewReader(raw)); err != nil {
		if recipients, err = age.ParseRecipients(bytes.NewReader(raw)); err != nil { //nolint:staticcheck
			return "", fmt.Errorf("failed to parse recipients: %w", err)
		}
	}

	var buf bytes.Buffer

	w, err := age.Encrypt(&buf, recipients...)
	if err != nil {
		return "", fmt.Errorf("failed to encrypt value: %w", err)
	}

	if _, err := w.Write(convert.ToByteSlice(value)); err != nil {
		return "", fmt.Errorf("failed to write value to encoder: %w", err)
	}

	if err := w.Close(); err != nil {
		return "", fmt.Errorf("failed to flush encoder: %w", err)
	}

	return buf.String(), nil
}

// Decode decrypts the piped age ciphertext with the given identities.
//
// Identity is the contents of an age identities file: one identity per line,
// with empty lines and lines starting with "#" ignored. It may be provided as
// a string or any value converted to bytes.
//
// Signatures:
//
//	( identity any, value any ) -> string
//
// Examples:
//
//	Age.Decode ( FileContent "identities.txt" ) ( Age.Encode ( FileContent "recipients.txt" ) "secret" ) -> secret
func (Age) Decode(identity, value any) (string, error) {
	identities, err := age.ParseIdentities(bytes.NewReader(convert.ToByteSlice(identity)))
	if err != nil {
		return "", fmt.Errorf("failed to parse identities: %w", err)
	}

	r, err := age.Decrypt(bytes.NewReader(convert.ToByteSlice(value)), identities...)
	if err != nil {
		return "", fmt.Errorf("failed to decrypt value: %w", err)
	}

	out, err := io.ReadAll(r)
	if err != nil {
		return "", fmt.Errorf("failed to read decrypted value: %w", err)
	}

	return string(out), nil
}

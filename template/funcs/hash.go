package funcs

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha3"
	"crypto/sha512"
	"encoding/hex"
	"hash"
	"hash/crc32"
	"hash/crc64"

	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/template"
)

var (
	crc64ECMA = crc64.MakeTable(crc64.ECMA)
	crc64ISO  = crc64.MakeTable(crc64.ISO)
)

// HashNamespace returns a function map exposing the [Hash] namespace
// as "hash".
func HashNamespace() template.FuncMap {
	return template.FuncMap{
		"hash": Namespace[Hash](),
	}
}

// HashFunctions returns a function map binding every [Hash] method under
// the "hash" prefix.
func HashFunctions() template.FuncMap {
	var ns Hash

	return NamespaceFunctions("hash", ns)
}

// Hash provides functions for computing checksums and cryptographic
// hashes of the piped value.
//
// Every function converts the piped value to a byte slice first:
// strings are used as their raw bytes, other values are converted
// to their string representation. All results are lowercase hex
// strings.
type Hash struct{}

// CRC32 computes the CRC-32 checksum of the piped value using the
// IEEE polynomial and returns it as a lowercase hex string.
//
// Signatures:
//
//	( value any ) -> string
func (Hash) CRC32(value any) (string, error) {
	return hashValue(crc32.NewIEEE(), value)
}

// CRC64 computes the CRC-64 checksum of the piped value using the
// ECMA polynomial and returns it as a lowercase hex string.
//
// Signatures:
//
//	( value any ) -> string
func (Hash) CRC64(value any) (string, error) {
	return hashValue(crc64.New(crc64ECMA), value)
}

// CRC64_ISO computes the CRC-64 checksum of the piped value using the
// ISO polynomial and returns it as a lowercase hex string.
//
// Signatures:
//
//	( value any ) -> string
func (Hash) CRC64_ISO(value any) (string, error) {
	return hashValue(crc64.New(crc64ISO), value)
}

// MD5 computes the MD5 hash of the piped value and returns it as a
// lowercase hex string.
//
// MD5 is cryptographically broken and must not be used for security
// purposes; it is suitable for non-cryptographic checksums and
// compatibility with legacy systems.
//
// Signatures:
//
//	( value any ) -> string
func (Hash) MD5(value any) (string, error) {
	return hashValue(md5.New(), value)
}

// SHA1 computes the SHA-1 hash of the piped value and returns it as a
// lowercase hex string.
//
// SHA-1 is cryptographically broken and should not be used for
// security purposes.
//
// Signatures:
//
//	( value any ) -> string
func (Hash) SHA1(value any) (string, error) {
	return hashValue(sha1.New(), value)
}

// SHA256_224 computes the SHA-224 hash of the piped value and returns
// it as a lowercase hex string.
//
// Signatures:
//
//	( value any ) -> string
func (Hash) SHA256_224(value any) (string, error) {
	return hashValue(sha256.New224(), value)
}

// SHA256 computes the SHA-256 hash of the piped value and returns it
// as a lowercase hex string.
//
// Signatures:
//
//	( value any ) -> string
func (Hash) SHA256(value any) (string, error) {
	return hashValue(sha256.New(), value)
}

// SHA3_224 computes the SHA-3 hash of the piped value with a 224-bit
// digest and returns it as a lowercase hex string.
//
// Signatures:
//
//	( value any ) -> string
func (Hash) SHA3_224(value any) (string, error) {
	return hashValue(sha3.New224(), value)
}

// SHA3_256 computes the SHA-3 hash of the piped value with a 256-bit
// digest and returns it as a lowercase hex string.
//
// Signatures:
//
//	( value any ) -> string
func (Hash) SHA3_256(value any) (string, error) {
	return hashValue(sha3.New256(), value)
}

// SHA3_384 computes the SHA-3 hash of the piped value with a 384-bit
// digest and returns it as a lowercase hex string.
//
// Signatures:
//
//	( value any ) -> string
func (Hash) SHA3_384(value any) (string, error) {
	return hashValue(sha3.New384(), value)
}

// SHA3_512 computes the SHA-3 hash of the piped value with a 512-bit
// digest and returns it as a lowercase hex string.
//
// Signatures:
//
//	( value any ) -> string
func (Hash) SHA3_512(value any) (string, error) {
	return hashValue(sha3.New512(), value)
}

// SHA512_224 computes the SHA-512/224 hash of the piped value and
// returns it as a lowercase hex string.
//
// Signatures:
//
//	( value any ) -> string
func (Hash) SHA512_224(value any) (string, error) {
	return hashValue(sha512.New512_224(), value)
}

// SHA512_256 computes the SHA-512/256 hash of the piped value and
// returns it as a lowercase hex string.
//
// Signatures:
//
//	( value any ) -> string
func (Hash) SHA512_256(value any) (string, error) {
	return hashValue(sha512.New512_256(), value)
}

// SHA512_384 computes the SHA-384 hash of the piped value and returns
// it as a lowercase hex string.
//
// Signatures:
//
//	( value any ) -> string
func (Hash) SHA512_384(value any) (string, error) {
	return hashValue(sha512.New384(), value)
}

// SHA512 computes the SHA-512 hash of the piped value and returns it
// as a lowercase hex string.
//
// Signatures:
//
//	( value any ) -> string
func (Hash) SHA512(value any) (string, error) {
	return hashValue(sha512.New(), value)
}

func hashValue(hasher hash.Hash, value any) (string, error) {
	hasher.Write(convert.ToByteSlice(value))

	return hex.EncodeToString(hasher.Sum(nil)), nil
}

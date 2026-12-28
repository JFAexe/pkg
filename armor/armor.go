// Package armor provides OpenPGP-style ASCII armoring of arbitrary
// payloads on top of PEM.
package armor

import (
	"bytes"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"slices"
	"strings"
)

type (
	// Block is a decoded armored PEM block. It is an alias of [pem.Block].
	Block = pem.Block
	// Headers maps armor header names to their values.
	Headers = map[string]string
)

var (
	// ErrNoPEMBlock is reported when the input contains no decodable
	// PEM block.
	ErrNoPEMBlock = errors.New("no PEM block found")
	// ErrMultipleBlocks is kept for compatibility with earlier versions
	// that rejected inputs with more than one PEM block. [Decode] now
	// returns only the first block; use [DecodeAll] to decode all blocks.
	//
	// Deprecated: Decode no longer reports this error.
	ErrMultipleBlocks = errors.New("multiple PEM blocks")
	// ErrCRC24Mismatch is reported when the OpenPGP CRC-24 checksum of the
	// decoded payload does not match the checksum line of the armor.
	ErrCRC24Mismatch = errors.New("CRC-24 mismatch")
	// ErrInvalidCRC24Line is reported when the armor contains a checksum
	// line that is not a valid OpenPGP CRC-24 line.
	ErrInvalidCRC24Line = errors.New("invalid CRC-24 line")
	// ErrInvalidValue is the base error reported when an argument is not
	// valid for armoring.
	ErrInvalidValue = errors.New("invalid value")
	// ErrInvalidType is reported together with [ErrInvalidValue] when a
	// block type is not a valid printable ASCII PEM token without colons.
	ErrInvalidType = errors.New("invalid block type")
	// ErrInvalidHeader is reported together with [ErrInvalidValue] when a
	// header key or value is not valid printable ASCII, or when a key
	// contains a colon.
	ErrInvalidHeader = errors.New("invalid header")
)

// Encode armors data as a PEM block, optionally adding an OpenPGP
// CRC-24 checksum line.
//
// The output has a "-----BEGIN type-----" line, optional headers followed
// by a blank line, base64 data wrapped at 64 characters, an optional
// OpenPGP CRC-24 checksum line ("=XXXX") and the END line. No blank line
// is written when there are no headers. Lines are terminated with CRLF.
// Without a checksum the output is plain PEM; with a checksum the line is
// accepted by [Decode] but not by the bare encoding/pem decoder, which
// treats the checksum line as invalid base64.
//
// Leading and trailing whitespace is trimmed from kind. The type and
// header keys must be printable ASCII without colons. Header values must
// be printable ASCII. Leading and trailing whitespace in header keys and
// values is not preserved: [Decode] trims it following encoding/pem
// behavior. Headers are written following encoding/pem order: "Proc-Type"
// first when present, the remaining headers sorted by key.
func Encode(kind string, data []byte, headers Headers, checksum bool) (string, error) {
	if kind = strings.TrimSpace(kind); !isPEMToken(kind) {
		return "", fmt.Errorf("%w: %w %#q", ErrInvalidValue, ErrInvalidType, kind)
	}

	if err := validateHeaders(headers); err != nil {
		return "", err
	}

	var buf bytes.Buffer

	if err := pem.Encode(&buf, &pem.Block{
		Type:    kind,
		Bytes:   data,
		Headers: headers,
	}); err != nil {
		return "", err
	}

	out := buf.String()

	if checksum {
		if i := strings.LastIndex(out, "\n-----END "); i >= 0 {
			out = out[:i] + "\n" + Checksum(data) + out[i:]
		}
	}

	return strings.ReplaceAll(out, "\n", "\r\n"), nil
}

// Decode dearmors the first block of data and returns it.
//
// Both LF and CRLF line endings are accepted. An OpenPGP CRC-24 checksum
// line is verified when present, a mismatch is an error wrapping
// [ErrCRC24Mismatch], and a malformed checksum line is an error wrapping
// [ErrInvalidCRC24Line]. Plain PEM without a checksum is decoded as is.
//
// The block type and header keys and values must be printable ASCII;
// invalid values return errors wrapping [ErrInvalidValue] together with
// [ErrInvalidType] or [ErrInvalidHeader]. Following encoding/pem behavior,
// leading and trailing whitespace around header keys and values is
// trimmed, so [Encode] followed by [Decode] normalizes such whitespace.
//
// Only the first block is decoded; other blocks and data after it are
// ignored. Use [DecodeAll] to decode every block.
func Decode(data []byte) (*Block, error) {
	block, _, found, err := findNextBlock(data)
	if err != nil {
		return nil, err
	}

	if !found {
		return nil, ErrNoPEMBlock
	}

	return block, nil
}

// DecodeAll dearmors every block in data and returns them in input order.
//
// Blocks are decoded with the same rules as [Decode], including checksum
// verification and ASCII validation. Data outside blocks is ignored.
// If data contains no decodable block, [ErrNoPEMBlock] is returned. On
// error, no partial result is returned.
func DecodeAll(data []byte) ([]*Block, error) {
	var blocks []*Block

	for rest := data; len(rest) > 0; {
		block, next, found, err := findNextBlock(rest)
		if err != nil {
			return nil, err
		}

		if !found {
			break
		}

		blocks = append(blocks, block)
		rest = next
	}

	if len(blocks) == 0 {
		return nil, ErrNoPEMBlock
	}

	return blocks, nil
}

// Verify reports whether data contains at least one armored block and
// every block is decodable and, when a CRC-24 checksum line is present,
// matches the payload. A checksum mismatch yields false with a nil error;
// malformed armor or an input without a decodable block returns an error.
// Data outside blocks is ignored.
func Verify(data []byte) (bool, error) {
	if _, err := DecodeAll(data); err != nil {
		if errors.Is(err, ErrCRC24Mismatch) {
			return false, nil
		}

		return false, err
	}

	return true, nil
}

// Checksum returns the OpenPGP CRC-24 checksum of data formatted as an
// armor checksum line.
func Checksum(data []byte) string {
	crc := crc24(data)

	return "=" + base64.StdEncoding.EncodeToString([]byte{
		byte(crc >> 16),
		byte(crc >> 8),
		byte(crc),
	})
}

func validateHeaders(headers Headers) error {
	keys := make([]string, 0, len(headers))
	for key := range headers {
		keys = append(keys, key)
	}

	slices.Sort(keys)

	for _, key := range keys {
		if !isPEMToken(key) {
			return fmt.Errorf("%w: %w key %#q", ErrInvalidValue, ErrInvalidHeader, key)
		}

		if !isPrintableASCII(headers[key]) {
			return fmt.Errorf("%w: %w %#q contains non-printable characters", ErrInvalidValue, ErrInvalidHeader, key)
		}
	}

	return nil
}

func findNextBlock(data []byte) (*Block, []byte, bool, error) {
	var (
		pos int

		begin = -1
	)

	for pos < len(data) {
		line, next := readLine(data, pos)
		trimmed := bytes.TrimRight(line, " \t\r")

		switch {
		case bytes.HasPrefix(trimmed, []byte("-----BEGIN ")):
			begin = pos
		case bytes.HasPrefix(trimmed, []byte("-----END ")) && begin >= 0:
			block, ok, err := decodeSegment(data[begin:next])
			if err != nil {
				return nil, nil, false, err
			}

			if ok {
				return block, data[next:], true, nil
			}

			begin = -1
		}

		pos = next
	}

	return nil, nil, false, nil
}

func decodeSegment(segment []byte) (*Block, bool, error) {
	clean, checksum := splitCRCLine(segment)

	block, _ := pem.Decode(clean)
	if block == nil {
		return nil, false, nil
	}

	if !isPEMToken(block.Type) {
		return nil, true, fmt.Errorf("%w: %w %#q", ErrInvalidValue, ErrInvalidType, block.Type)
	}

	if err := validateHeaders(block.Headers); err != nil {
		return nil, true, err
	}

	if checksum != "" {
		if err := verifyCRC24(checksum, block.Bytes); err != nil {
			return nil, true, err
		}
	}

	return block, true, nil
}

func readLine(data []byte, pos int) (line []byte, next int) {
	if i := bytes.IndexByte(data[pos:], '\n'); i >= 0 {
		return data[pos : pos+i], pos + i + 1
	}

	return data[pos:], len(data)
}

func splitCRCLine(data []byte) (clean []byte, checksum string) {
	begin := bytes.Index(data, []byte("-----BEGIN "))
	if begin < 0 {
		return data, ""
	}

	idx := bytes.Index(data[begin:], []byte("\n-----END "))
	if idx < 0 {
		return data, ""
	}

	idx += begin

	var (
		start   = bytes.LastIndexByte(data[:idx], '\n') + 1
		line    = bytes.TrimSuffix(data[start:idx], []byte("\r"))
		trimmed = bytes.TrimLeft(line, " \t")
	)

	if len(trimmed) == 0 || trimmed[0] != '=' {
		return data, ""
	}

	out := make([]byte, 0, len(data)-len(line))

	out = append(out, data[:start]...)
	out = append(out, data[idx+1:]...)

	return out, string(line)
}

func verifyCRC24(line string, data []byte) error {
	if len(line) != 5 || line[0] != '=' {
		return fmt.Errorf("%w %#q: expected '=' followed by 4 base64 characters", ErrInvalidCRC24Line, line)
	}

	if strings.ContainsAny(line[1:], "\r\n") {
		return fmt.Errorf("%w %#q: unexpected line break", ErrInvalidCRC24Line, line)
	}

	raw, err := base64.StdEncoding.Strict().DecodeString(line[1:])
	if err != nil {
		return fmt.Errorf("%w %#q: %w", ErrInvalidCRC24Line, line, err)
	}

	if len(raw) != 3 {
		return fmt.Errorf("%w %#q: expected 3 checksum bytes, got %d", ErrInvalidCRC24Line, line, len(raw))
	}

	var got uint32

	for _, b := range raw {
		got = got<<8 | uint32(b)
	}

	if want := crc24(data); got != want {
		return fmt.Errorf("%w: got %06X, expected %06X", ErrCRC24Mismatch, got, want)
	}

	return nil
}

func isPEMToken(s string) bool {
	return s != "" && !strings.ContainsRune(s, ':') && isPrintableASCII(s)
}

func isPrintableASCII(s string) bool {
	for _, r := range s {
		if r < ' ' || r > '~' {
			return false
		}
	}

	return true
}

func crc24(data []byte) uint32 {
	const (
		initial = 0xB704CE
		poly    = 0x1864CFB
	)

	crc := uint32(initial)

	for _, b := range data {
		crc ^= uint32(b) << 16

		for i := 0; i < 8; i++ {
			crc <<= 1

			if crc&0x1000000 != 0 {
				crc ^= poly
			}
		}
	}

	return crc & 0xFFFFFF
}

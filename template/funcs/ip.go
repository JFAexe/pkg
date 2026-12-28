package funcs

import (
	"encoding/binary"
	"fmt"
	"math"
	"net/netip"
	"strings"

	"github.com/JFAexe/pkg/convert"
	"github.com/JFAexe/pkg/template"
)

var (
	ipV4Loopback  = netip.MustParseAddr("127.0.0.1")
	ipV4Broadcast = netip.MustParseAddr("255.255.255.255")
)

// IPNamespace returns a function map exposing the [IP] namespace
// as "ip".
func IPNamespace() template.FuncMap {
	return template.FuncMap{
		"ip": Namespace[IP](),
	}
}

// IPFunctions returns a function map binding every [IP] method under
// the "ip" prefix.
func IpFunctions() template.FuncMap {
	var ns IP

	return NamespaceFunctions("ip", ns)
}

// IP provides functions for working with IP addresses and prefixes.
//
// Addresses and prefixes use [netip.Addr] and [netip.Prefix]. Inputs are
// converted with [convert.ToIP] and [convert.ToIPPrefix]: strings, integers,
// byte slices, errors and [fmt.Stringer] values are accepted; invalid input
// yields the zero value.
type IP struct{}

// V4Unspecified returns the IPv4 unspecified address 0.0.0.0.
//
// Signatures:
//
//	( ) -> netip.Addr
//
// Examples:
//
//	IP.V4Unspecified -> 0.0.0.0
func (IP) V4Unspecified() netip.Addr {
	return netip.IPv4Unspecified()
}

// V4Loopback returns the IPv4 loopback address 127.0.0.1.
//
// Signatures:
//
//	( ) -> netip.Addr
//
// Examples:
//
//	IP.V4Loopback -> 127.0.0.1
func (IP) V4Loopback() netip.Addr {
	return ipV4Loopback
}

// V4Broadcast returns the IPv4 broadcast address 255.255.255.255.
//
// Signatures:
//
//	( ) -> netip.Addr
//
// Examples:
//
//	IP.V4Broadcast -> 255.255.255.255
func (IP) V4Broadcast() netip.Addr {
	return ipV4Broadcast
}

// V6Unspecified returns the IPv6 unspecified address ::.
//
// Signatures:
//
//	( ) -> netip.Addr
//
// Examples:
//
//	IP.V6Unspecified -> ::
func (IP) V6Unspecified() netip.Addr {
	return netip.IPv6Unspecified()
}

// V6Loopback returns the IPv6 loopback address ::1.
//
// Signatures:
//
//	( ) -> netip.Addr
//
// Examples:
//
//	IP.V6Loopback -> ::1
func (IP) V6Loopback() netip.Addr {
	return netip.IPv6Loopback()
}

// V6LinkLocalAllNodes returns the IPv6 link-local all-nodes
// multicast address ff02::1.
//
// Signatures:
//
//	( ) -> netip.Addr
//
// Examples:
//
//	IP.V6LinkLocalAllNodes -> ff02::1
func (IP) V6LinkLocalAllNodes() netip.Addr {
	return netip.IPv6LinkLocalAllNodes()
}

// V6LinkLocalAllRouters returns the IPv6 link-local all-routers
// multicast address ff02::2.
//
// Signatures:
//
//	( ) -> netip.Addr
//
// Examples:
//
//	IP.V6LinkLocalAllRouters -> ff02::2
func (IP) V6LinkLocalAllRouters() netip.Addr {
	return netip.IPv6LinkLocalAllRouters()
}

// V6Zone returns the IPv6 zone of the piped address, an empty string
// when the address has no zone.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	IP.V6Zone "fe80::1%eth0" -> eth0
//	IP.V6Zone "2001:db8::1" -> ""
func (IP) V6Zone(value any) string {
	return convert.ToIP(value).Zone()
}

// Broadcast returns the broadcast address of the piped IPv4 prefix.
//
// The prefix is masked first, so host bits of the input are ignored.
// The zero Addr is returned for invalid prefixes and for non-IPv4
// prefixes.
//
// Signatures:
//
//	( prefix any ) -> netip.Addr
//
// Examples:
//
//	IP.Broadcast "192.0.2.1/24" -> 192.0.2.255
//	"2001:db8::/32" | IP.Broadcast -> invalid IP
func (IP) Broadcast(prefix any) netip.Addr {
	p := convert.ToIPPrefix(prefix)

	if !p.IsValid() {
		return netip.Addr{}
	}

	a := p.Masked().Addr()

	if !a.Is4() {
		return netip.Addr{}
	}

	var (
		out [4]byte

		b4 = a.As4()
		n  = binary.BigEndian.Uint32(b4[:]) | math.MaxUint32>>uint32(p.Bits())
	)

	binary.BigEndian.PutUint32(out[:], n)

	return netip.AddrFrom4(out)
}

// Netmask returns the netmask of the piped IPv4 prefix,
// e.g. 255.255.255.0 for /24.
//
// The zero Addr is returned for invalid prefixes and for non-IPv4
// prefixes.
//
// Signatures:
//
//	( prefix any ) -> netip.Addr
//
// Examples:
//
//	IP.Netmask "192.0.2.0/24" -> 255.255.255.0
//	IP.Netmask "192.0.2.0/8" -> 255.0.0.0
func (IP) Netmask(prefix any) netip.Addr {
	p := convert.ToIPPrefix(prefix)

	if !p.IsValid() {
		return netip.Addr{}
	}

	if !p.Addr().Is4() {
		return netip.Addr{}
	}

	var (
		out [4]byte

		n = ^uint32(0) << uint32(32-p.Bits())
	)

	binary.BigEndian.PutUint32(out[:], n)

	return netip.AddrFrom4(out)
}

// Prefix applies mask bits to the piped IP address and returns
// the resulting prefix.
//
// Returns an error when the address is invalid or the mask is outside
// [0, address bit length]. On error the zero Prefix is returned.
//
// Signatures:
//
//	( mask int, value any ) -> netip.Prefix
//
// Examples:
//
//	IP.Prefix 24 "192.0.2.1" -> 192.0.2.0/24
//	"2001:db8::1" | IP.Prefix 32 -> 2001:db8::/32
func (IP) Prefix(mask, value any) (netip.Prefix, error) {
	ip := convert.ToIP(value)

	if !ip.IsValid() {
		return netip.Prefix{}, fmt.Errorf("invalid ip address %v", value)
	}

	return ip.Prefix(convert.ToInt(mask))
}

// Next returns the address following the piped one.
//
// The zero Addr is returned for invalid addresses.
//
// Signatures:
//
//	( value any ) -> netip.Addr
//
// Examples:
//
//	IP.Next "192.0.2.1" -> 192.0.2.2
func (IP) Next(value any) netip.Addr {
	if ip := convert.ToIP(value); ip.IsValid() {
		return ip.Next()
	}

	return netip.Addr{}
}

// Prev returns the address preceding the piped one.
//
// The zero Addr is returned for invalid addresses.
//
// Signatures:
//
//	( value any ) -> netip.Addr
//
// Examples:
//
//	IP.Prev "192.0.2.1" -> 192.0.2.0
func (IP) Prev(value any) netip.Addr {
	if ip := convert.ToIP(value); ip.IsValid() {
		return ip.Prev()
	}

	return netip.Addr{}
}

// Equal reports whether the piped address is equal to other.
//
// Signatures:
//
//	( other any, value any ) -> bool
//
// Examples:
//
//	IP.Equal "192.0.2.1" "192.0.2.1" -> true
//	"192.0.2.1" | IP.Equal "192.0.2.2" -> false
func (IP) Equal(other, value any) bool {
	return convert.ToIP(value) == convert.ToIP(other)
}

// Compare compares the piped address with other:
// -1 when value is less, 0 when equal, +1 when greater.
//
// The zero Addr sorts before any valid address.
//
// Signatures:
//
//	( other any, value any ) -> int
//
// Examples:
//
//	IP.Compare "192.0.2.2" "192.0.2.1" -> -1
//	IP.Compare "192.0.2.1" "192.0.2.1" -> 0
func (IP) Compare(other, value any) int {
	return convert.ToIP(value).Compare(convert.ToIP(other))
}

// Between reports whether the piped address falls into the inclusive
// range from lo to hi.
//
// An invalid boundary is open: the check is skipped on that side.
//
// Signatures:
//
//	( lo any, hi any, value any ) -> bool
//
// Examples:
//
//	IP.Between "192.0.2.1" "192.0.2.10" "192.0.2.5" -> true
//	"192.0.2.50" | IP.Between "192.0.2.1" "192.0.2.10" -> false
func (IP) Between(lo, hi, value any) bool {
	ip := convert.ToIP(value)

	if !ip.IsValid() {
		return false
	}

	var (
		l = convert.ToIP(lo)
		h = convert.ToIP(hi)
	)

	return (!l.IsValid() || l.Compare(ip) <= 0) && (!h.IsValid() || ip.Compare(h) <= 0)
}

// Version returns the IP version of the piped address:
// 4, 6, or 0 for invalid addresses.
//
// Signatures:
//
//	( value any ) -> int
//
// Examples:
//
//	IP.Version "192.0.2.1" -> 4
//	"2001:db8::1" | IP.Version -> 6
func (IP) Version(value any) int {
	switch ip := convert.ToIP(value); {
	case ip.Is4():
		return 4
	case ip.Is6():
		return 6
	default:
		return 0
	}
}

// ToV4 returns the piped address when it is an IPv4 address,
// the zero Addr otherwise.
//
// Signatures:
//
//	( value any ) -> netip.Addr
//
// Examples:
//
//	IP.ToV4 "192.0.2.1" -> 192.0.2.1
//	IP.ToV4 "2001:db8::1" -> invalid IP
func (IP) ToV4(value any) netip.Addr {
	if ip := convert.ToIP(value); ip.Is4() {
		return ip
	}

	return netip.Addr{}
}

// ToV6 returns the piped address when it is an IPv6 address,
// the zero Addr otherwise.
//
// Signatures:
//
//	( value any ) -> netip.Addr
//
// Examples:
//
//	IP.ToV6 "2001:db8::1" -> 2001:db8::1
//	IP.ToV6 "192.0.2.1" -> invalid IP
func (IP) ToV6(value any) netip.Addr {
	if ip := convert.ToIP(value); ip.Is6() {
		return ip
	}

	return netip.Addr{}
}

// ToV4Mapped converts the piped IPv4 address to an IPv4-mapped IPv6
// address, e.g. ::ffff:192.0.2.1.
//
// Addresses that are invalid or already IPv6 are returned unchanged.
//
// Signatures:
//
//	( value any ) -> netip.Addr
//
// Examples:
//
//	IP.ToV4Mapped "192.0.2.1" -> ::ffff:192.0.2.1
//	IP.ToV4Mapped "2001:db8::1" -> 2001:db8::1
func (IP) ToV4Mapped(value any) netip.Addr {
	ip := convert.ToIP(value)

	if !ip.IsValid() || !ip.Is4() {
		return ip
	}

	return netip.AddrFrom16(ip.As16())
}

// IsValid reports whether the piped value is a valid IP address.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	IP.IsValid "192.0.2.1" -> true
//	IP.IsValid "999.0.0.1" -> false
func (IP) IsValid(value any) bool {
	return convert.ToIP(value).IsValid()
}

// IsV4 reports whether the piped address is an IPv4 address.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	IP.IsV4 "192.0.2.1" -> true
//	IP.IsV4 "2001:db8::1" -> false
func (ns IP) IsV4(value any) bool {
	return ns.Version(value) == 4
}

// IsV6 reports whether the piped address is an IPv6 address.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	IP.IsV6 "2001:db8::1" -> true
//	IP.IsV6 "192.0.2.1" -> false
func (ns IP) IsV6(value any) bool {
	return ns.Version(value) == 6
}

// IsUnspecified reports whether the piped address is the unspecified
// address 0.0.0.0 or ::.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	IP.IsUnspecified "0.0.0.0" -> true
//	IP.IsUnspecified "192.0.2.1" -> false
func (IP) IsUnspecified(value any) bool {
	ip := convert.ToIP(value)

	return ip.IsValid() && ip.IsUnspecified()
}

// IsLoopback reports whether the piped address is a loopback address,
// e.g. 127.0.0.1 or ::1.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	IP.IsLoopback "127.0.0.1" -> true
//	IP.IsLoopback "192.0.2.1" -> false
func (IP) IsLoopback(value any) bool {
	ip := convert.ToIP(value)

	return ip.IsValid() && ip.IsLoopback()
}

// IsPrivate reports whether the piped address is a private address,
// e.g. 192.168.0.1 or 10.0.0.1.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	IP.IsPrivate "192.168.1.1" -> true
//	IP.IsPrivate "192.0.2.1" -> false
func (IP) IsPrivate(value any) bool {
	ip := convert.ToIP(value)

	return ip.IsValid() && ip.IsPrivate()
}

// IsMulticast reports whether the piped address is a multicast address,
// e.g. 224.0.0.1 or ff02::1.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	IP.IsMulticast "ff02::1" -> true
//	IP.IsMulticast "192.0.2.1" -> false
func (IP) IsMulticast(value any) bool {
	ip := convert.ToIP(value)

	return ip.IsValid() && ip.IsMulticast()
}

// IsGlobalUnicast reports whether the piped address is a global unicast
// address: neither unspecified, loopback, multicast nor link-local.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	IP.IsGlobalUnicast "192.0.2.1" -> true
//	IP.IsGlobalUnicast "127.0.0.1" -> false
func (IP) IsGlobalUnicast(value any) bool {
	ip := convert.ToIP(value)

	return ip.IsValid() && ip.IsGlobalUnicast()
}

// IsLinkLocalUnicast reports whether the piped address is a link-local
// unicast address, e.g. 169.254.0.1 or fe80::1.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	IP.IsLinkLocalUnicast "fe80::1" -> true
//	IP.IsLinkLocalUnicast "192.0.2.1" -> false
func (IP) IsLinkLocalUnicast(value any) bool {
	ip := convert.ToIP(value)

	return ip.IsValid() && ip.IsLinkLocalUnicast()
}

// IsLinkLocalMulticast reports whether the piped address is a link-local
// multicast address, e.g. 224.0.0.1 or ff02::1.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	IP.IsLinkLocalMulticast "ff02::1" -> true
//	IP.IsLinkLocalMulticast "239.1.2.3" -> false
func (IP) IsLinkLocalMulticast(value any) bool {
	ip := convert.ToIP(value)

	return ip.IsValid() && ip.IsLinkLocalMulticast()
}

// IsInterfaceLocalMulticast reports whether the piped address is an
// interface-local multicast address, e.g. ff01::1.
//
// Signatures:
//
//	( value any ) -> bool
//
// Examples:
//
//	IP.IsInterfaceLocalMulticast "ff01::1" -> true
//	IP.IsInterfaceLocalMulticast "ff02::1" -> false
func (IP) IsInterfaceLocalMulticast(value any) bool {
	ip := convert.ToIP(value)

	return ip.IsValid() && ip.IsInterfaceLocalMulticast()
}

// Overlaps reports whether the piped prefix and other share any
// addresses.
//
// Signatures:
//
//	( other any, value any ) -> bool
//
// Examples:
//
//	IP.Overlaps "192.0.2.0/24" "192.0.2.128/25" -> true
//	IP.Overlaps "192.0.2.0/24" "192.0.3.0/24" -> false
func (IP) Overlaps(other, value any) bool {
	var (
		a = convert.ToIPPrefix(value)
		b = convert.ToIPPrefix(other)
	)

	return a.IsValid() && b.IsValid() && a.Overlaps(b)
}

// InSubnet reports whether the piped address belongs to prefix.
//
// Signatures:
//
//	( prefix any, value any ) -> bool
//
// Examples:
//
//	IP.InSubnet "192.0.2.0/24" "192.0.2.1" -> true
//	"192.0.3.1" | IP.InSubnet "192.0.2.0/24" -> false
func (IP) InSubnet(prefix, value any) bool {
	ip := convert.ToIP(value)

	if !ip.IsValid() {
		return false
	}

	p := convert.ToIPPrefix(prefix)

	return p.IsValid() && p.Contains(ip.WithZone(""))
}

// Masked masks the piped address with the given number of bits
// and returns the network address.
//
// The zero Addr is returned for invalid addresses and for bit counts
// outside the [0, BitLen] range.
//
// Signatures:
//
//	( bits int, value any ) -> netip.Addr
//
// Examples:
//
//	IP.Masked 24 "192.0.2.1" -> 192.0.2.0
//	IP.Masked 16 "192.0.2.1" -> 192.0.0.0
func (IP) Masked(bits, value any) netip.Addr {
	ip := convert.ToIP(value)

	if !ip.IsValid() {
		return netip.Addr{}
	}

	if b := convert.ToInt(bits); b >= 0 && b <= ip.BitLen() {
		p, _ := ip.Prefix(b)

		return p.Addr()
	}

	return netip.Addr{}
}

// Reverse returns the reverse DNS name of the piped address:
// the in-addr.arpa. form for IPv4 and the ip6.arpa. form for IPv6.
//
// An empty string is returned for invalid addresses.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	IP.Reverse "192.0.2.1" -> 1.2.0.192.in-addr.arpa.
//	IP.Reverse "2001:db8::1" -> 1.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.8.b.d.0.1.0.0.2.ip6.arpa.
func (IP) Reverse(value any) string {
	ip := convert.ToIP(value)

	if !ip.IsValid() {
		return ""
	}

	if ip.Is4() {
		b := ip.As4()

		return fmt.Sprintf("%d.%d.%d.%d.in-addr.arpa.", b[3], b[2], b[1], b[0])
	}

	const hexDigits = "0123456789abcdef"

	var (
		sb strings.Builder

		b = ip.As16()
	)

	for i := 15; i >= 0; i-- {
		sb.WriteByte(hexDigits[b[i]&0x0F])
		sb.WriteByte('.')
		sb.WriteByte(hexDigits[b[i]>>4])
		sb.WriteByte('.')
	}

	sb.WriteString("ip6.arpa.")

	return sb.String()
}

// Expand returns the piped address in its full form: IPv4 addresses
// are returned as-is, IPv6 addresses with every group written out.
//
// An empty string is returned for invalid addresses.
//
// Signatures:
//
//	( value any ) -> string
//
// Examples:
//
//	IP.Expand "2001:db8::1" -> 2001:0db8:0000:0000:0000:0000:0000:0001
//	IP.Expand "192.0.2.1" -> 192.0.2.1
func (IP) Expand(value any) string {
	ip := convert.ToIP(value)

	if !ip.IsValid() {
		return ""
	}

	if ip.Is4() {
		return ip.String()
	}

	var (
		sb strings.Builder

		b = ip.As16()
	)

	sb.Grow(39)

	for i := 0; i < 16; i += 2 {
		if i > 0 {
			sb.WriteByte(':')
		}

		fmt.Fprintf(&sb, "%02x%02x", b[i], b[i+1])
	}

	return sb.String()
}

// Is exposes the predicate methods of the IP namespace as a map,
// so they can be passed as predicates.
//
// Examples:
//
//	List "192.168.1.1" "2001:db8::1" | List.Filter IP.Is.Private -> [192.168.1.1]
//	List "192.0.2.1" "10.0.0.1" | List.Filter IP.Is.InSubnet "192.0.2.0/24" -> [192.0.2.1]
func (ns IP) Is() template.FuncMap {
	return template.FuncMap{
		"Valid":                   ns.IsValid,
		"V4":                      ns.IsV4,
		"V6":                      ns.IsV6,
		"Unspecified":             ns.IsUnspecified,
		"Loopback":                ns.IsLoopback,
		"Private":                 ns.IsPrivate,
		"Multicast":               ns.IsMulticast,
		"GlobalUnicast":           ns.IsGlobalUnicast,
		"LinkLocalUnicast":        ns.IsLinkLocalUnicast,
		"LinkLocalMulticast":      ns.IsLinkLocalMulticast,
		"InterfaceLocalMulticast": ns.IsInterfaceLocalMulticast,
		"Overlaps":                ns.Overlaps,
		"InSubnet":                ns.InSubnet,
	}
}

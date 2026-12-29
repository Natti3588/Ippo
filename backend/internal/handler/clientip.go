package handler

import (
	"net/http"
	"net/netip"
	"strings"
)

// clientIP は利用者の IP アドレスを返す。
//
// X-Forwarded-For の末尾には、CloudFront が利用者の IP アドレスを、ALB が CloudFront の
// IP アドレスを足すので、右から2番目を使う。それより左は利用者が自由に書ける。
//
// IPv6 は1つの契約で多数のアドレスを使えるため、先頭の64ビットでまとめる。
func clientIP(r *http.Request) netip.Prefix {
	forwarded := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	if len(forwarded) >= 2 {
		addr, err := netip.ParseAddr(strings.TrimSpace(forwarded[len(forwarded)-2]))
		if err == nil {
			return ipPrefix(addr)
		}
	}

	// ローカルでは CloudFront と ALB を通らないので、接続元を使う。
	remote, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return netip.Prefix{}
	}
	return ipPrefix(remote.Addr())
}

func ipPrefix(addr netip.Addr) netip.Prefix {
	addr = addr.Unmap()
	if addr.Is4() {
		return netip.PrefixFrom(addr, 32)
	}
	return netip.PrefixFrom(addr.WithZone(""), 64).Masked()
}

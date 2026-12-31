package handler

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
)

func TestClientIP(t *testing.T) {
	tests := []struct {
		name      string
		forwarded []string
		want      string
	}{
		{"右から2番目を使う", []string{"198.51.100.7, 130.176.0.1"}, "198.51.100.7/32"},
		{"先頭の偽の値は使わない", []string{"1.1.1.1, 198.51.100.7, 130.176.0.1"}, "198.51.100.7/32"},
		{"複数行のヘッダーはつなげる", []string{"1.1.1.1", "198.51.100.7, 130.176.0.1"}, "198.51.100.7/32"},
		{"IPv6 は先頭の64ビットでまとめる", []string{"2001:db8:1:2:aaaa::1, 130.176.0.1"}, "2001:db8:1:2::/64"},
		{"IPv6 の形で書いた IPv4 は IPv4 として扱う", []string{"::ffff:198.51.100.7, 130.176.0.1"}, "198.51.100.7/32"},
		{"ヘッダーがなければ接続元", nil, "10.0.0.9/32"},
		{"値が1つなら接続元", []string{"198.51.100.7"}, "10.0.0.9/32"},
		{"読めない値なら接続元", []string{"unknown, 130.176.0.1"}, "10.0.0.9/32"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/api/auth/login", nil)
			r.RemoteAddr = "10.0.0.9:1234"
			for _, v := range tt.forwarded {
				r.Header.Add("X-Forwarded-For", v)
			}

			if got := clientIP(r); got != netip.MustParsePrefix(tt.want) {
				t.Errorf("clientIP = %v, want %v", got, tt.want)
			}
		})
	}
}

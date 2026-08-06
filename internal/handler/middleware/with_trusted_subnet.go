package middleware

import (
	"net"
	"net/http"
	"strings"
)

// RealIPHeader — заголовок, из которого берётся IP-адрес клиента при проверке подсети.
const RealIPHeader = "X-Real-IP"

// TrustedSubnetMiddleware ограничивает доступ к защищённым эндпоинтам,
// пропуская только запросы с IP-адресом из доверенной подсети.
type TrustedSubnetMiddleware struct {
	subnet *net.IPNet
}

// NewTrustedSubnetMiddleware создаёт middleware по строковому представлению CIDR.
func NewTrustedSubnetMiddleware(cidr string) (*TrustedSubnetMiddleware, error) {
	if cidr == "" {
		return &TrustedSubnetMiddleware{}, nil
	}
	_, subnet, err := net.ParseCIDR(cidr)
	if err != nil {
		return nil, err
	}
	return &TrustedSubnetMiddleware{subnet: subnet}, nil
}

// Handle возвращает HTTP-хендлер, который пропускает запрос дальше, только если
// IP-адрес из заголовка X-Real-IP входит в доверенную подсеть.
// В остальных случаях возвращается 403 Forbidden.
func (m *TrustedSubnetMiddleware) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if m.subnet == nil {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}

		ip := parseRealIP(r.Header.Get(RealIPHeader))
		if ip == nil || !m.subnet.Contains(ip) {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// parseRealIP разбирает значение заголовка X-Real-IP.
func parseRealIP(value string) net.IP {
	value = strings.TrimSpace(value)
	if ip := net.ParseIP(value); ip != nil {
		return ip
	}
	if host, _, err := net.SplitHostPort(value); err == nil {
		return net.ParseIP(strings.TrimSpace(host))
	}
	return nil
}

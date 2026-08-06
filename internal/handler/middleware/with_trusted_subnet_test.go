package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func serveWithSubnet(t *testing.T, cidr, realIP string) (int, bool) {
	t.Helper()

	m, err := NewTrustedSubnetMiddleware(cidr)
	require.NoError(t, err)

	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	})

	req := httptest.NewRequest(http.MethodGet, "/api/internal/stats", nil)
	if realIP != "" {
		req.Header.Set(RealIPHeader, realIP)
	}
	w := httptest.NewRecorder()
	m.Handle(next).ServeHTTP(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	return resp.StatusCode, called
}

func TestTrustedSubnetMiddlewareAllowsIPFromSubnet(t *testing.T) {
	status, called := serveWithSubnet(t, "192.168.1.0/24", "192.168.1.15")

	assert.Equal(t, http.StatusOK, status)
	assert.True(t, called, "next handler must be called for a trusted IP")
}

func TestTrustedSubnetMiddlewareDeniesIPOutsideSubnet(t *testing.T) {
	status, called := serveWithSubnet(t, "192.168.1.0/24", "10.0.0.1")

	assert.Equal(t, http.StatusForbidden, status)
	assert.False(t, called, "next handler must not be called for an untrusted IP")
}

func TestTrustedSubnetMiddlewareDeniesMissingHeader(t *testing.T) {
	status, called := serveWithSubnet(t, "192.168.1.0/24", "")

	assert.Equal(t, http.StatusForbidden, status)
	assert.False(t, called, "next handler must not be called without X-Real-IP")
}

func TestTrustedSubnetMiddlewareDeniesInvalidIP(t *testing.T) {
	status, called := serveWithSubnet(t, "192.168.1.0/24", "not-an-ip")

	assert.Equal(t, http.StatusForbidden, status)
	assert.False(t, called, "next handler must not be called for a malformed X-Real-IP")
}

func TestTrustedSubnetMiddlewareAllowsIPWithPort(t *testing.T) {
	status, called := serveWithSubnet(t, "192.168.1.0/24", "192.168.1.15:443")

	assert.Equal(t, http.StatusOK, status)
	assert.True(t, called, "next handler must be called for a trusted IP with port")
}

func TestTrustedSubnetMiddlewareAllowsIPv6WithPort(t *testing.T) {
	status, called := serveWithSubnet(t, "2001:db8::/32", "[2001:db8::1]:443")

	assert.Equal(t, http.StatusOK, status)
	assert.True(t, called, "next handler must be called for a trusted IPv6 with port")
}

func TestTrustedSubnetMiddlewareAllowsIPv6WithoutPort(t *testing.T) {
	status, called := serveWithSubnet(t, "2001:db8::/32", "2001:db8::1")

	assert.Equal(t, http.StatusOK, status)
	assert.True(t, called, "next handler must be called for a trusted IPv6 without port")
}

func TestTrustedSubnetMiddlewareDeniesIPWithPortOutsideSubnet(t *testing.T) {
	status, called := serveWithSubnet(t, "192.168.1.0/24", "10.0.0.1:443")

	assert.Equal(t, http.StatusForbidden, status)
	assert.False(t, called, "next handler must not be called for an untrusted IP with port")
}

func TestTrustedSubnetMiddlewareDeniesWhenSubnetIsEmpty(t *testing.T) {
	status, called := serveWithSubnet(t, "", "192.168.1.15")

	assert.Equal(t, http.StatusForbidden, status)
	assert.False(t, called, "next handler must not be called when trusted subnet is not configured")
}

func TestNewTrustedSubnetMiddlewareInvalidCIDR(t *testing.T) {
	_, err := NewTrustedSubnetMiddleware("192.168.1.0/64")

	assert.Error(t, err)
}

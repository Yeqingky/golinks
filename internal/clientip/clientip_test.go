package clientip

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestResolve(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.RemoteAddr = "10.0.0.5:1234"
	request.Header.Set("X-Forwarded-For", "203.0.113.80, 10.0.0.1")

	if got := Resolve(request, "HTTP_X_FORWARDED_FOR"); got != "203.0.113.80" {
		t.Fatalf("Resolve(XFF) = %q, want 203.0.113.80", got)
	}
	if got := Resolve(request, ""); got != "203.0.113.80" {
		t.Fatalf("Resolve(default) = %q, want 203.0.113.80", got)
	}
	if got := Resolve(request, RemoteAddrSource); got != "10.0.0.5" {
		t.Fatalf("Resolve(REMOTE_ADDR) = %q, want 10.0.0.5", got)
	}
}

func TestResolveFallsBackToRemote(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.RemoteAddr = "198.51.100.20:443"
	for _, source := range []string{"HTTP_X_REAL_IP", "HTTP_INVALID!NAME", "REMOTE_ADDR"} {
		if got := Resolve(request, source); got != "198.51.100.20" {
			t.Fatalf("Resolve(%q) = %q, want remote peer", source, got)
		}
	}
}

func TestCandidates(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.RemoteAddr = "127.0.0.1:8080"
	request.Header.Set("X-Forwarded-For", "203.0.113.10, 10.0.0.1")
	request.Header.Set("X-Real-IP", "198.51.100.10")
	request.Header.Set("Sec-Ch-Ua-Full-Version-List", `"Chromium";v="24.0.0.0"`)

	sources := Candidates(request)
	if len(sources) < 4 {
		t.Fatalf("Candidates() returned %d sources: %#v", len(sources), sources)
	}
	if sources[0].Source != RemoteAddrSource || sources[0].IP != "127.0.0.1" {
		t.Fatalf("first candidate = %#v, want REMOTE_ADDR", sources[0])
	}

	found := make(map[string]string, len(sources))
	for _, source := range sources {
		found[source.Source] = source.IP
	}
	if found["HTTP_X_FORWARDED_FOR"] != "203.0.113.10" {
		t.Fatalf("XFF candidate = %q", found["HTTP_X_FORWARDED_FOR"])
	}
	if found["HTTP_X_REAL_IP"] != "198.51.100.10" {
		t.Fatalf("X-Real-IP candidate = %q", found["HTTP_X_REAL_IP"])
	}
	if found["HTTP_SEC_CH_UA_FULL_VERSION_LIST"] != "24.0.0.0" {
		t.Fatalf("version-list candidate = %q", found["HTTP_SEC_CH_UA_FULL_VERSION_LIST"])
	}
}

func TestValidSource(t *testing.T) {
	for _, source := range []string{"", "REMOTE_ADDR", "HTTP_X_FORWARDED_FOR", "HTTP_X_REAL_IP_2"} {
		if !ValidSource(source) {
			t.Fatalf("ValidSource(%q) = false, want true", source)
		}
	}
	for _, source := range []string{"X-Forwarded-For", "HTTP_", "HTTP_X-FORWARDED-FOR", "REMOTE_ADDR_EXTRA"} {
		if ValidSource(source) {
			t.Fatalf("ValidSource(%q) = true, want false", source)
		}
	}
}

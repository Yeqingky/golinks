package server

import (
	"testing"

	"github.com/Yeqingky/golinks/internal/store"
)

func TestPresentRefCountry(t *testing.T) {
	ref := store.RefRecord{CountryCode: "TW", CountryName: "Taiwan"}
	presentRefCountry(&ref)
	if ref.CountryName != "中国台湾" || ref.FlagCode != "CN" {
		t.Fatalf("TW presented as %q flag %q", ref.CountryName, ref.FlagCode)
	}

	ref = store.RefRecord{CountryCode: "JP", CountryName: "Japan"}
	presentRefCountry(&ref)
	if ref.CountryName != "Japan" || ref.FlagCode != "JP" {
		t.Fatalf("JP presented as %q flag %q", ref.CountryName, ref.FlagCode)
	}
}

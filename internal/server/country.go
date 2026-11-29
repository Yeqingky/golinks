package server

import (
	"strings"

	"github.com/Yeqingky/golinks/internal/store"
)

// presentRefCountry normalizes country fields before a ref leaves the API. The
// frontend only renders flag_code, so all China regions use the mainland flag
// and their China labels.
func presentRefCountry(ref *store.RefRecord) {
	code := strings.ToUpper(strings.TrimSpace(ref.CountryCode))
	ref.CountryCode = code
	ref.FlagCode = code
	switch code {
	case "TW":
		ref.CountryName = "中国台湾"
		ref.FlagCode = "CN"
	case "HK":
		ref.CountryName = "中国香港"
		ref.FlagCode = "CN"
	case "MO":
		ref.CountryName = "中国澳门"
		ref.FlagCode = "CN"
	}
}

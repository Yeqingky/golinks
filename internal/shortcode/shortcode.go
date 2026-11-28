package shortcode

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"
)

const (
	// MaxLength is the maximum configurable generated code length.
	MaxLength = 64
	minLength = 1
)

var (
	digitChars       = "0123456789"
	upperChars       = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	lowerChars       = "abcdefghijklmnopqrstuvwxyz"
	ErrEmptyAlphabet = errors.New("at least one character type must remain after filtering")
	ErrInvalidRules  = errors.New("invalid code generation rules")
)

// Rules describes the configurable random code generator.
type Rules struct {
	MinLength int
	MaxLength int
	Digits    bool
	Uppercase bool
	Lowercase bool
	Filter    string
}

// ValidateRules checks lengths, enabled character types and filtering.
func ValidateRules(rules Rules) error {
	if rules.MinLength < minLength || rules.MaxLength > MaxLength || rules.MinLength > rules.MaxLength {
		return ErrInvalidRules
	}
	_, err := alphabet(rules)
	return err
}

// Generate returns a cryptographically random path using rules.
func Generate(rules Rules) (string, error) {
	chars, err := alphabet(rules)
	if err != nil {
		return "", err
	}
	lengthRange := int64(rules.MaxLength - rules.MinLength + 1)
	lengthOffset, err := randomInt(lengthRange)
	if err != nil {
		return "", err
	}
	length := rules.MinLength + int(lengthOffset)
	max := big.NewInt(int64(len(chars)))
	code := make([]byte, length)
	for i := range code {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", fmt.Errorf("generate short code: %w", err)
		}
		code[i] = chars[n.Int64()]
	}
	return string(code), nil
}

func alphabet(rules Rules) ([]byte, error) {
	if rules.MinLength < minLength || rules.MaxLength > MaxLength || rules.MinLength > rules.MaxLength {
		return nil, ErrInvalidRules
	}

	filtered := make(map[rune]struct{})
	for _, raw := range strings.Split(rules.Filter, ",") {
		part := strings.TrimSpace(raw)
		if part == "" {
			continue
		}
		chars := []rune(part)
		if len(chars) != 1 {
			return nil, errors.New("filter entries must be single characters")
		}
		filtered[chars[0]] = struct{}{}
	}

	var builder strings.Builder
	seen := make(map[rune]struct{})
	add := func(source string) {
		for _, char := range source {
			if _, excluded := filtered[char]; excluded {
				continue
			}
			if _, exists := seen[char]; exists {
				continue
			}
			seen[char] = struct{}{}
			builder.WriteRune(char)
		}
	}
	if rules.Digits {
		add(digitChars)
	}
	if rules.Uppercase {
		add(upperChars)
	}
	if rules.Lowercase {
		add(lowerChars)
	}
	if builder.Len() == 0 {
		return nil, ErrEmptyAlphabet
	}
	return []byte(builder.String()), nil
}

func randomInt(max int64) (int64, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(max))
	if err != nil {
		return 0, fmt.Errorf("generate random number: %w", err)
	}
	return n.Int64(), nil
}

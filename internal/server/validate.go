package server

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Yeqingky/golinks/internal/clientip"
	"github.com/Yeqingky/golinks/internal/shortcode"
	"github.com/Yeqingky/golinks/internal/store"
)

const (
	maxTitleRunes          = 256
	maxTags                = 10
	maxTagRunes            = 32
	maxCodeLength          = 64
	maxRedisMemory         = 1_048_576
	maxOrphanRetentionDays = 3650
)

var (
	codePattern     = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
	hostnamePattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]*[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]*[a-z0-9])?)*$`)
	reservedCodes   = map[string]struct{}{
		"admin":   {},
		"api":     {},
		"assets":  {},
		"healthz": {},
	}
)

func validateTargetURL(raw string) (string, error) {
	target := strings.TrimSpace(raw)
	if target == "" {
		return "", errors.New("目标 URL 不能为空")
	}
	if len(target) > 4096 {
		return "", errors.New("目标 URL 过长")
	}
	parsed, err := url.Parse(target)
	if err != nil {
		return "", errors.New("目标 URL 格式不正确")
	}
	if !strings.EqualFold(parsed.Scheme, "http") && !strings.EqualFold(parsed.Scheme, "https") {
		return "", errors.New("目标 URL 仅支持 http 或 https")
	}
	if parsed.Host == "" {
		return "", errors.New("目标 URL 格式不正确")
	}
	return target, nil
}

func validateTitle(raw string) (string, error) {
	title := strings.TrimSpace(raw)
	if title == "" {
		return "", errors.New("标题不能为空")
	}
	if utf8.RuneCountInString(title) > maxTitleRunes {
		return "", errors.New("标题不能超过 256 个字符")
	}
	return title, nil
}

func validateCustomCode(raw string) (string, error) {
	code := strings.TrimSpace(raw)
	if !codePattern.MatchString(code) {
		return "", errors.New("短码需为 1-64 位字母、数字、- 或 _")
	}
	if _, reserved := reservedCodes[strings.ToLower(code)]; reserved {
		return "", errors.New("该短码为系统保留路径")
	}
	return code, nil
}

func validateTags(raw []string) ([]string, error) {
	tags := make([]string, 0, len(raw))
	seen := make(map[string]struct{}, len(raw))
	for _, value := range raw {
		tag := strings.TrimSpace(value)
		if tag == "" {
			continue
		}
		if utf8.RuneCountInString(tag) > maxTagRunes {
			return nil, fmt.Errorf("单个标签不能超过 %d 个字符", maxTagRunes)
		}
		if _, exists := seen[tag]; exists {
			continue
		}
		seen[tag] = struct{}{}
		tags = append(tags, tag)
	}
	if len(tags) > maxTags {
		return nil, fmt.Errorf("标签不能超过 %d 个", maxTags)
	}
	return tags, nil
}

func validateMaxClicks(value *int64) error {
	if value != nil && *value < 1 {
		return errors.New("访问次数上限必须大于 0")
	}
	return nil
}

func validateRedirectStatus(status *int) error {
	if status == nil {
		return nil
	}
	if !validRedirectStatus(*status) {
		return errors.New("重定向状态仅支持 301、302、307 或 308")
	}
	return nil
}

func normalizeTime(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	utc := value.UTC()
	return &utc
}

func validateExpiry(value *time.Time) error {
	if value == nil {
		return nil
	}
	if !value.After(time.Now()) {
		return errors.New("过期时间必须晚于当前时间")
	}
	return nil
}

func validateTimeWindow(startsAt, expiresAt *time.Time) error {
	if startsAt != nil && expiresAt != nil && !startsAt.Before(*expiresAt) {
		return errors.New("起始时间必须早于过期时间")
	}
	return nil
}

func normalizeDomainHost(raw string) (string, error) {
	host := strings.ToLower(strings.TrimSpace(raw))
	host = strings.TrimSuffix(host, ".")
	if host == "" {
		return "", errors.New("域名不能为空")
	}
	if strings.ContainsAny(host, "/:?# ") || len(host) > 253 {
		return "", errors.New("域名格式不正确")
	}
	if !hostnamePattern.MatchString(host) {
		return "", errors.New("域名格式不正确")
	}
	for label := range strings.SplitSeq(host, ".") {
		if len(label) > 63 {
			return "", errors.New("域名格式不正确")
		}
	}
	return host, nil
}

func validateDomainParams(raw store.DomainParams) (store.DomainParams, error) {
	host, err := normalizeDomainHost(raw.Host)
	if err != nil {
		return store.DomainParams{}, err
	}
	baseURL, err := validateOptionalTargetURL(raw.BaseURL)
	if err != nil {
		return store.DomainParams{}, err
	}
	notFoundURL, err := validateOptionalTargetURL(raw.NotFoundURL)
	if err != nil {
		return store.DomainParams{}, err
	}
	invalidURL, err := validateOptionalTargetURL(raw.InvalidURL)
	if err != nil {
		return store.DomainParams{}, err
	}
	return store.DomainParams{
		Host:        host,
		BaseURL:     baseURL,
		NotFoundURL: notFoundURL,
		InvalidURL:  invalidURL,
	}, nil
}

func validateOptionalTargetURL(raw string) (string, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", nil
	}
	return validateTargetURL(value)
}

func validateSettings(raw store.Settings) (store.Settings, error) {
	ipSource := clientip.NormalizeSource(raw.IPSource)
	if !clientip.ValidSource(ipSource) {
		return store.Settings{}, errors.New("IP 来源格式不正确")
	}
	if raw.CodeMinLength < 1 || raw.CodeMaxLength > maxCodeLength || raw.CodeMinLength > raw.CodeMaxLength {
		return store.Settings{}, errors.New("随机路径长度需在 1-64 之间且最小值不大于最大值")
	}

	codeFilter, err := normalizeCodeFilter(raw.CodeFilter)
	if err != nil {
		return store.Settings{}, err
	}
	rules := shortcode.Rules{
		MinLength: raw.CodeMinLength,
		MaxLength: raw.CodeMaxLength,
		Digits:    raw.CodeDigits,
		Uppercase: raw.CodeUppercase,
		Lowercase: raw.CodeLowercase,
		Filter:    codeFilter,
	}
	if err := shortcode.ValidateRules(rules); err != nil {
		return store.Settings{}, errors.New("至少需要保留一种可用字符")
	}
	if !validRedirectStatus(raw.DefaultRedirectStatus) {
		return store.Settings{}, errors.New("默认重定向状态仅支持 301、302、307 或 308")
	}
	if raw.RedisMaxMemoryMB < 0 || raw.RedisMaxMemoryMB > maxRedisMemory {
		return store.Settings{}, errors.New("Redis 内存上限超出范围")
	}
	if raw.OrphanRetentionDays < 1 || raw.OrphanRetentionDays > maxOrphanRetentionDays {
		return store.Settings{}, errors.New("孤立请求保留天数需在 1-3650 之间")
	}

	return store.Settings{
		IPSource:              ipSource,
		CodeMinLength:         raw.CodeMinLength,
		CodeMaxLength:         raw.CodeMaxLength,
		CodeDigits:            raw.CodeDigits,
		CodeUppercase:         raw.CodeUppercase,
		CodeLowercase:         raw.CodeLowercase,
		CodeFilter:            codeFilter,
		RecordOrphans:         raw.RecordOrphans,
		OrphanRetentionDays:   raw.OrphanRetentionDays,
		DefaultRedirectStatus: raw.DefaultRedirectStatus,
		RedisMaxMemoryMB:      raw.RedisMaxMemoryMB,
	}, nil
}

func normalizeCodeFilter(raw string) (string, error) {
	parts := make([]string, 0, 8)
	seen := make(map[rune]struct{})
	for _, value := range strings.Split(raw, ",") {
		part := strings.TrimSpace(value)
		if part == "" {
			continue
		}
		runes := []rune(part)
		if len(runes) != 1 {
			return "", errors.New("过滤字符需为单个字符，并使用英文逗号分隔")
		}
		if _, exists := seen[runes[0]]; exists {
			continue
		}
		seen[runes[0]] = struct{}{}
		parts = append(parts, part)
	}
	return strings.Join(parts, ","), nil
}

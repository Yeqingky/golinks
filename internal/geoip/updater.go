package geoip

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	releaseAPI      = "https://api.github.com/repos/Yeqingky/IPinfo_mmdb/releases/latest"
	assetName       = "ipinfo_lite.mmdb"
	updateInterval  = 12 * time.Hour
	metadataTimeout = 30 * time.Second
	downloadTimeout = 10 * time.Minute
	maxAssetBytes   = 64 << 20
	userAgent       = "golinks-geoip-updater"
	releaseAPIMedia = "application/vnd.github+json"
)

type releaseAsset struct {
	Name               string `json:"name"`
	Digest             string `json:"digest"`
	Size               int64  `json:"size"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

type releaseInfo struct {
	TagName string         `json:"tag_name"`
	Assets  []releaseAsset `json:"assets"`
}

// Updater checks the configured release every 12 hours and downloads the
// ipinfo_lite.mmdb asset when its SHA-256 digest differs from the local file.
type Updater struct {
	dir        string
	service    *Service
	logger     *slog.Logger
	client     *http.Client
	onLoaded   func()
	loadedHash string
}

// NewUpdater creates a file-backed GeoIP updater. onLoaded is called after a
// database is loaded so missing historical countries can be backfilled.
func NewUpdater(dir string, service *Service, logger *slog.Logger, onLoaded func()) *Updater {
	return &Updater{
		dir:      dir,
		service:  service,
		logger:   logger,
		client:   &http.Client{},
		onLoaded: onLoaded,
	}
}

// Run performs an initial check with retries and then checks every 12 hours
// once the initial check succeeds. It is intended to run in a goroutine.
func (u *Updater) Run(ctx context.Context) {
	u.cleanupTempFiles()

	attempt := 0
	for !u.sync(ctx) {
		if ctx.Err() != nil {
			return
		}
		delay := initialRetryDelay(attempt)
		attempt++
		u.logger.Warn("geoip initial check failed; retrying", "delay", delay.String())
		if !wait(ctx, delay) {
			return
		}
	}

	ticker := time.NewTicker(updateInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			u.sync(ctx)
		}
	}
}

func initialRetryDelay(attempt int) time.Duration {
	switch attempt {
	case 0:
		return time.Minute
	case 1:
		return 5 * time.Minute
	case 2:
		return 15 * time.Minute
	default:
		return time.Hour
	}
}

func wait(ctx context.Context, delay time.Duration) bool {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func (u *Updater) cleanupTempFiles() {
	if err := os.MkdirAll(u.dir, 0o755); err != nil {
		u.logger.Warn("create geoip directory failed", "dir", u.dir, "error", err)
		return
	}
	pattern := filepath.Join(u.dir, "."+assetName+"-*.tmp")
	temps, err := filepath.Glob(pattern)
	if err != nil {
		u.logger.Warn("find stale geoip temp files failed", "dir", u.dir, "error", err)
		return
	}
	for _, path := range temps {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			u.logger.Warn("remove stale geoip temp file failed", "path", path, "error", err)
		}
	}
}

func (u *Updater) sync(ctx context.Context) bool {
	if err := os.MkdirAll(u.dir, 0o755); err != nil {
		u.logger.Warn("create geoip directory failed", "dir", u.dir, "error", err)
		return false
	}

	path := filepath.Join(u.dir, assetName)
	localHash, err := fileSHA256(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		u.logger.Warn("hash local geoip database failed", "path", path, "error", err)
	}

	// Load an existing file before contacting GitHub so the service still works
	// when the update check cannot reach the network.
	if err == nil && u.loadedHash == "" {
		if err := u.load(path, localHash); err != nil {
			u.logger.Warn("load local geoip database failed", "path", path, "error", err)
		}
	}

	release, err := u.fetchRelease(ctx)
	if err != nil {
		u.logger.Warn("check geoip release failed", "error", err)
		return false
	}

	asset, err := findAsset(release, assetName)
	if err != nil {
		u.logger.Warn("find geoip release asset failed", "tag", release.TagName, "error", err)
		return false
	}
	if asset.Size > maxAssetBytes {
		u.logger.Warn("geoip release asset is too large", "tag", release.TagName, "size", asset.Size)
		return false
	}

	remoteHash, err := parseSHA256Digest(asset.Digest)
	if err != nil {
		u.logger.Warn("geoip release asset has no usable digest", "tag", release.TagName, "error", err)
		return false
	}

	if localHash == remoteHash {
		if u.loadedHash != remoteHash {
			if err := u.load(path, remoteHash); err != nil {
				u.logger.Warn("load geoip database failed", "path", path, "error", err)
				return false
			}
		} else {
			u.logger.Info("geoip database is up to date", "tag", release.TagName, "sha256", remoteHash)
		}
		return true
	}

	tempPath, err := u.download(ctx, asset, remoteHash)
	if err != nil {
		u.logger.Warn("download geoip database failed", "tag", release.TagName, "error", err)
		return false
	}
	defer os.Remove(tempPath)
	if err := u.installDownloaded(tempPath, path, remoteHash); err != nil {
		u.logger.Warn("install downloaded geoip database failed", "path", path, "error", err)
		return false
	}
	u.logger.Info("geoip database updated", "tag", release.TagName, "sha256", remoteHash)
	return true
}

func (u *Updater) installDownloaded(tempPath, target, hash string) error {
	reader, err := openDatabase(tempPath)
	if err != nil {
		return fmt.Errorf("validate downloaded mmdb: %w", err)
	}
	if err := os.Rename(tempPath, target); err != nil {
		_ = reader.Close()
		return err
	}
	u.service.install(reader)
	u.loadedHash = hash
	if u.onLoaded != nil {
		u.onLoaded()
	}
	return nil
}

func (u *Updater) fetchRelease(ctx context.Context) (releaseInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, metadataTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, releaseAPI, nil)
	if err != nil {
		return releaseInfo{}, err
	}
	req.Header.Set("Accept", releaseAPIMedia)
	req.Header.Set("User-Agent", userAgent)

	resp, err := u.client.Do(req)
	if err != nil {
		return releaseInfo{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return releaseInfo{}, fmt.Errorf("release API returned %s", resp.Status)
	}

	var release releaseInfo
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&release); err != nil {
		return releaseInfo{}, fmt.Errorf("decode release API: %w", err)
	}
	return release, nil
}

func findAsset(release releaseInfo, name string) (releaseAsset, error) {
	for _, asset := range release.Assets {
		if asset.Name == name {
			return asset, nil
		}
	}
	return releaseAsset{}, fmt.Errorf("asset %q not found", name)
}

func (u *Updater) download(ctx context.Context, asset releaseAsset, expectedHash string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, downloadTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, asset.BrowserDownloadURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := u.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download returned %s", resp.Status)
	}
	if resp.ContentLength > maxAssetBytes {
		return "", fmt.Errorf("download is too large: %d bytes", resp.ContentLength)
	}

	temp, err := os.CreateTemp(u.dir, "."+assetName+"-*.tmp")
	if err != nil {
		return "", err
	}
	tempName := temp.Name()
	keep := false
	defer func() {
		_ = temp.Close()
		if !keep {
			_ = os.Remove(tempName)
		}
	}()

	hash := sha256.New()
	written, err := io.Copy(io.MultiWriter(temp, hash), io.LimitReader(resp.Body, maxAssetBytes+1))
	if err != nil {
		return "", err
	}
	if written > maxAssetBytes {
		return "", fmt.Errorf("download exceeds %d bytes", maxAssetBytes)
	}
	if err := temp.Sync(); err != nil {
		return "", err
	}
	if err := temp.Close(); err != nil {
		return "", err
	}

	actualHash := hex.EncodeToString(hash.Sum(nil))
	if !strings.EqualFold(actualHash, expectedHash) {
		return "", fmt.Errorf("sha256 mismatch: got %s, want %s", actualHash, expectedHash)
	}
	if err := os.Chmod(tempName, 0o644); err != nil {
		return "", err
	}
	keep = true
	return tempName, nil
}

func (u *Updater) load(path, hash string) error {
	if err := u.service.LoadFile(path); err != nil {
		return err
	}
	u.loadedHash = hash
	if u.onLoaded != nil {
		u.onLoaded()
	}
	u.logger.Info("geoip database loaded", "path", path, "sha256", hash)
	return nil
}

func fileSHA256(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func parseSHA256Digest(digest string) (string, error) {
	algorithm, value, found := strings.Cut(digest, ":")
	if !found || !strings.EqualFold(algorithm, "sha256") {
		return "", fmt.Errorf("unsupported digest %q", digest)
	}
	if len(value) != sha256.Size*2 {
		return "", fmt.Errorf("invalid sha256 digest %q", digest)
	}
	if _, err := hex.DecodeString(value); err != nil {
		return "", fmt.Errorf("invalid sha256 digest %q", digest)
	}
	return strings.ToLower(value), nil
}

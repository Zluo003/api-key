package service

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/util/logredact"
)

var (
	ErrNoUpdateAvailable         = infraerrors.Conflict("ALREADY_UP_TO_DATE", "no update available; current version is latest")
	ErrRollbackVersionNotAllowed = infraerrors.BadRequest("ROLLBACK_VERSION_NOT_ALLOWED", "version is not in the allowed rollback list")

	errChecksumDownload = errors.New("failed to download checksums")

	allowedUpdateDownloadHosts = []string{
		allowedDownloadHost,
		allowedAssetHost,
		allowedReleaseAssetHost,
	}

	reUpdateURLUserInfo    = regexp.MustCompile(`([a-zA-Z][a-zA-Z0-9+.-]*://)([^\s/"'<>]+@)`)
	reUpdateURLQueryString = regexp.MustCompile(`([a-zA-Z][a-zA-Z0-9+.-]*://[^\s"'<>?#]+)\?[^\s"'<>#]*`)
	reUpdateBearerToken    = regexp.MustCompile(`(?i)\bbearer\s+[^\s"',;]+`)
	reUpdateGitHubToken    = regexp.MustCompile(`\b(?:gh[pousr]_[0-9A-Za-z_]{10,}|github_pat_[0-9A-Za-z_]{10,})\b`)
)

const (
	updateCacheKey = "update_check_cache"
	updateCacheTTL = 1200 // 20 minutes
	githubRepo     = "Zluo003/api-key"

	// Security: allowed download domains for updates
	allowedDownloadHost     = "github.com"
	allowedAssetHost        = "objects.githubusercontent.com"
	allowedReleaseAssetHost = "release-assets.githubusercontent.com"

	// Security: max download size (500MB)
	maxDownloadSize = 500 * 1024 * 1024

	// Security: cap user-facing error details to keep responses bounded and clean
	maxUpdateErrorDetailLen = 300

	// Rollback: expose at most the 3 most recent versions older than current
	maxRollbackVersions = 3
	// Fetch a few extra releases so filtering (current/newer/prerelease) still leaves enough candidates
	rollbackFetchPageSize = 15
)

// UpdateCache defines cache operations for update service
type UpdateCache interface {
	GetUpdateInfo(ctx context.Context) (string, error)
	SetUpdateInfo(ctx context.Context, data string, ttl time.Duration) error
}

// GitHubReleaseClient 获取 GitHub release 信息的接口
type GitHubReleaseClient interface {
	FetchLatestRelease(ctx context.Context, repo string) (*GitHubRelease, error)
	FetchRecentReleases(ctx context.Context, repo string, perPage int) ([]*GitHubRelease, error)
	DownloadFile(ctx context.Context, url, dest string, maxSize int64) error
	FetchChecksumFile(ctx context.Context, url string) ([]byte, error)
}

// UpdateService handles software updates
type UpdateService struct {
	cache          UpdateCache
	githubClient   GitHubReleaseClient
	currentVersion string
	buildType      string // "source" for manual builds, "release" for CI builds
	resolveExePath func() (string, error)
}

// NewUpdateService creates a new UpdateService
func NewUpdateService(cache UpdateCache, githubClient GitHubReleaseClient, version, buildType string) *UpdateService {
	return &UpdateService{
		cache:          cache,
		githubClient:   githubClient,
		currentVersion: version,
		buildType:      buildType,
	}
}

// UpdateInfo contains update information
type UpdateInfo struct {
	CurrentVersion string       `json:"current_version"`
	LatestVersion  string       `json:"latest_version"`
	HasUpdate      bool         `json:"has_update"`
	ReleaseInfo    *ReleaseInfo `json:"release_info,omitempty"`
	Cached         bool         `json:"cached"`
	Warning        string       `json:"warning,omitempty"`
	BuildType      string       `json:"build_type"` // "source" or "release"
}

// ReleaseInfo contains GitHub release details
type ReleaseInfo struct {
	Name        string  `json:"name"`
	Body        string  `json:"body"`
	PublishedAt string  `json:"published_at"`
	HTMLURL     string  `json:"html_url"`
	Assets      []Asset `json:"assets,omitempty"`
}

// Asset represents a release asset
type Asset struct {
	Name        string `json:"name"`
	DownloadURL string `json:"download_url"`
	Size        int64  `json:"size"`
}

// GitHubRelease represents GitHub API response
type GitHubRelease struct {
	TagName     string        `json:"tag_name"`
	Name        string        `json:"name"`
	Body        string        `json:"body"`
	PublishedAt string        `json:"published_at"`
	HTMLURL     string        `json:"html_url"`
	Draft       bool          `json:"draft"`
	Prerelease  bool          `json:"prerelease"`
	Assets      []GitHubAsset `json:"assets"`
}

// RollbackVersion describes a release version the system can roll back to
type RollbackVersion struct {
	Version     string `json:"version"` // without "v" prefix, e.g. "0.1.146"
	PublishedAt string `json:"published_at"`
	HTMLURL     string `json:"html_url"`
}

type GitHubAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
}

// CheckUpdate checks for available updates
func (s *UpdateService) CheckUpdate(ctx context.Context, force bool) (*UpdateInfo, error) {
	// Try cache first
	if !force {
		if cached, err := s.getFromCache(ctx); err == nil && cached != nil {
			return cached, nil
		}
	}

	// Fetch from GitHub
	info, err := s.fetchLatestRelease(ctx)
	if err != nil {
		// Return cached on error
		if cached, cacheErr := s.getFromCache(ctx); cacheErr == nil && cached != nil {
			cached.Warning = "Using cached data: " + err.Error()
			return cached, nil
		}
		return &UpdateInfo{
			CurrentVersion: s.currentVersion,
			LatestVersion:  s.currentVersion,
			HasUpdate:      false,
			Warning:        err.Error(),
			BuildType:      s.buildType,
		}, nil
	}

	// Cache result
	s.saveToCache(ctx, info)
	return info, nil
}

// PerformUpdate downloads and applies the update
// Uses atomic file replacement pattern for safe in-place updates
func (s *UpdateService) PerformUpdate(ctx context.Context) error {
	info, err := s.CheckUpdate(ctx, true)
	if err != nil {
		return wrapUpdateCheckError(err)
	}
	if info == nil {
		return infraerrors.ServiceUnavailable("UPDATE_RELEASE_INFO_MISSING", "release information is unavailable; please retry update check")
	}

	if !info.HasUpdate {
		if info.ReleaseInfo == nil && strings.TrimSpace(info.Warning) != "" {
			return infraerrors.ServiceUnavailable(
				"UPDATE_FETCH_RELEASE_FAILED",
				fmt.Sprintf("failed to fetch latest release: %s", sanitizeUpdateErrorDetail(info.Warning)),
			)
		}
		return ErrNoUpdateAvailable
	}

	if info.ReleaseInfo == nil {
		return infraerrors.ServiceUnavailable("UPDATE_RELEASE_INFO_MISSING", "release metadata is missing; cannot locate update package")
	}

	return s.applyReleaseAssets(ctx, info.ReleaseInfo.Assets)
}

// applyReleaseAssets downloads the platform archive from the given release assets,
// verifies its checksum, and atomically swaps the running binary.
// Shared by PerformUpdate (latest) and RollbackToVersion (specific older version).
func (s *UpdateService) applyReleaseAssets(ctx context.Context, releaseAssets []Asset) error {
	// Find matching archive and checksum for current platform
	archiveName := s.getArchiveName()
	var downloadURL string
	var checksumURL string

	for _, asset := range releaseAssets {
		if strings.Contains(asset.Name, archiveName) && !strings.HasSuffix(asset.Name, ".txt") {
			downloadURL = asset.DownloadURL
		}
		if asset.Name == "checksums.txt" {
			checksumURL = asset.DownloadURL
		}
	}

	if downloadURL == "" {
		return infraerrors.NotFound(
			"UPDATE_ASSET_NOT_FOUND",
			fmt.Sprintf("no compatible release found for %s/%s", runtime.GOOS, runtime.GOARCH),
		)
	}

	// SECURITY: Validate download URL is from trusted domain
	if err := validateDownloadURL(downloadURL); err != nil {
		return infraerrors.Forbidden(
			"UPDATE_UNTRUSTED_DOWNLOAD_URL",
			fmt.Sprintf("invalid download URL: %s", sanitizeUpdateErrorDetail(err.Error())),
		).WithCause(err)
	}
	if checksumURL != "" {
		if err := validateDownloadURL(checksumURL); err != nil {
			return infraerrors.Forbidden(
				"UPDATE_UNTRUSTED_CHECKSUM_URL",
				fmt.Sprintf("invalid checksum URL: %s", sanitizeUpdateErrorDetail(err.Error())),
			).WithCause(err)
		}
	}

	// Get current executable path
	exePath, err := s.executablePath()
	if err != nil {
		return infraerrors.InternalServer(
			"UPDATE_EXECUTABLE_PATH_FAILED",
			fmt.Sprintf("failed to resolve executable path: %s", sanitizeUpdateErrorDetail(err.Error())),
		).WithCause(err)
	}

	exeDir := filepath.Dir(exePath)

	// Create temp directory in the SAME directory as executable
	// This ensures os.Rename is atomic (same filesystem)
	tempDir, err := os.MkdirTemp(exeDir, ".sub2api-update-*")
	if err != nil {
		return wrapUpdateFilesystemError(
			"UPDATE_DIR_NOT_WRITABLE",
			"UPDATE_TEMP_DIR_FAILED",
			fmt.Sprintf("failed to create temp dir in %s", exeDir),
			exeDir,
			err,
		)
	}
	defer func() { _ = os.RemoveAll(tempDir) }()

	// Download archive
	archivePath := filepath.Join(tempDir, archiveFilenameFromURL(downloadURL))
	if err := s.downloadFile(ctx, downloadURL, archivePath); err != nil {
		return wrapUpdateDownloadError("download", err)
	}

	// Verify checksum if available
	if checksumURL != "" {
		if err := s.verifyChecksum(ctx, archivePath, checksumURL); err != nil {
			return wrapUpdateChecksumError(err)
		}
	}

	// Extract binary from archive
	newBinaryPath := filepath.Join(tempDir, "sub2api")
	if err := s.extractBinary(archivePath, newBinaryPath); err != nil {
		return infraerrors.InternalServer(
			"UPDATE_EXTRACT_FAILED",
			fmt.Sprintf("extraction failed: %s", sanitizeUpdateErrorDetail(err.Error())),
		).WithCause(err)
	}

	// Set executable permission before replacement
	if err := os.Chmod(newBinaryPath, 0755); err != nil {
		return wrapUpdateFilesystemError(
			"UPDATE_PERMISSION_DENIED",
			"UPDATE_CHMOD_FAILED",
			"chmod failed",
			exeDir,
			err,
		)
	}

	// Atomic replacement using rename pattern:
	// 1. Rename current -> backup (atomic on Unix)
	// 2. Rename new -> current (atomic on Unix, same filesystem)
	// If step 2 fails, restore backup
	backupPath := exePath + ".backup"

	// Remove old backup if exists
	_ = os.Remove(backupPath)

	// Step 1: Move current binary to backup
	if err := os.Rename(exePath, backupPath); err != nil {
		return wrapUpdateFilesystemError(
			"UPDATE_DIR_NOT_WRITABLE",
			"UPDATE_BACKUP_FAILED",
			"backup failed",
			exeDir,
			err,
		)
	}

	// Step 2: Move new binary to target location (atomic, same filesystem)
	if err := os.Rename(newBinaryPath, exePath); err != nil {
		// Restore backup on failure
		if restoreErr := os.Rename(backupPath, exePath); restoreErr != nil {
			return infraerrors.InternalServer(
				"UPDATE_REPLACE_AND_RESTORE_FAILED",
				fmt.Sprintf(
					"replace failed and restore failed: %s (restore error: %s)",
					sanitizeUpdateErrorDetail(err.Error()),
					sanitizeUpdateErrorDetail(restoreErr.Error()),
				),
			).WithCause(err)
		}
		return wrapUpdateFilesystemError(
			"UPDATE_DIR_NOT_WRITABLE",
			"UPDATE_REPLACE_FAILED",
			"replace failed (restored backup)",
			exeDir,
			err,
		)
	}

	// Success - backup file is kept for rollback capability
	// It will be cleaned up on next successful update
	return nil
}

// Rollback restores the previous version
func (s *UpdateService) Rollback() error {
	exePath, err := s.executablePath()
	if err != nil {
		return infraerrors.InternalServer(
			"ROLLBACK_EXECUTABLE_PATH_FAILED",
			fmt.Sprintf("failed to resolve executable path: %s", sanitizeUpdateErrorDetail(err.Error())),
		).WithCause(err)
	}

	backupFile := exePath + ".backup"
	if _, err := os.Stat(backupFile); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return infraerrors.NotFound("ROLLBACK_BACKUP_NOT_FOUND", "no backup found; rollback requires a previous in-place update")
		}
		return wrapUpdateFilesystemError(
			"ROLLBACK_PERMISSION_DENIED",
			"ROLLBACK_STAT_FAILED",
			"failed to inspect backup file",
			filepath.Dir(exePath),
			err,
		)
	}

	// Replace current with backup
	if err := os.Rename(backupFile, exePath); err != nil {
		return wrapUpdateFilesystemError(
			"ROLLBACK_DIR_NOT_WRITABLE",
			"ROLLBACK_FAILED",
			"rollback failed",
			filepath.Dir(exePath),
			err,
		)
	}

	return nil
}

// ListRollbackVersions returns up to maxRollbackVersions release versions that are
// strictly older than the current version (the current version itself is excluded),
// newest first. Draft and prerelease entries are skipped.
func (s *UpdateService) ListRollbackVersions(ctx context.Context) ([]RollbackVersion, error) {
	releases, err := s.fetchRollbackCandidates(ctx)
	if err != nil {
		return nil, err
	}

	versions := make([]RollbackVersion, 0, len(releases))
	for _, r := range releases {
		versions = append(versions, RollbackVersion{
			Version:     strings.TrimPrefix(r.TagName, "v"),
			PublishedAt: r.PublishedAt,
			HTMLURL:     r.HTMLURL,
		})
	}
	return versions, nil
}

// RollbackToVersion downloads and installs a specific older version.
// The target must be one of the versions returned by ListRollbackVersions;
// anything else (including the current version) is rejected.
func (s *UpdateService) RollbackToVersion(ctx context.Context, version string) error {
	target := strings.TrimPrefix(strings.TrimSpace(version), "v")
	if target == "" {
		return ErrRollbackVersionNotAllowed
	}

	releases, err := s.fetchRollbackCandidates(ctx)
	if err != nil {
		return infraerrors.ServiceUnavailable(
			"UPDATE_FETCH_RELEASES_FAILED",
			fmt.Sprintf("failed to fetch release list: %s", sanitizeUpdateErrorDetail(err.Error())),
		).WithCause(err)
	}

	var match *GitHubRelease
	for _, r := range releases {
		if strings.TrimPrefix(r.TagName, "v") == target {
			match = r
			break
		}
	}
	if match == nil {
		return ErrRollbackVersionNotAllowed
	}

	assets := make([]Asset, len(match.Assets))
	for i, a := range match.Assets {
		assets[i] = Asset{
			Name:        a.Name,
			DownloadURL: a.BrowserDownloadURL,
			Size:        a.Size,
		}
	}

	return s.applyReleaseAssets(ctx, assets)
}

// fetchRollbackCandidates fetches recent releases and keeps the newest
// maxRollbackVersions entries strictly older than the current version.
func (s *UpdateService) fetchRollbackCandidates(ctx context.Context) ([]*GitHubRelease, error) {
	releases, err := s.githubClient.FetchRecentReleases(ctx, githubRepo, rollbackFetchPageSize)
	if err != nil {
		return nil, err
	}

	seen := make(map[string]bool, len(releases))
	candidates := make([]*GitHubRelease, 0, maxRollbackVersions)
	for _, r := range releases {
		if r == nil || r.Draft || r.Prerelease {
			continue
		}
		v := strings.TrimPrefix(r.TagName, "v")
		if v == "" || seen[v] {
			continue
		}
		// Only versions strictly older than current (also excludes current itself)
		if compareVersions(v, s.currentVersion) >= 0 {
			continue
		}
		seen[v] = true
		candidates = append(candidates, r)
	}

	sort.SliceStable(candidates, func(i, j int) bool {
		return compareVersions(
			strings.TrimPrefix(candidates[i].TagName, "v"),
			strings.TrimPrefix(candidates[j].TagName, "v"),
		) > 0
	})

	if len(candidates) > maxRollbackVersions {
		candidates = candidates[:maxRollbackVersions]
	}
	return candidates, nil
}

func (s *UpdateService) fetchLatestRelease(ctx context.Context) (*UpdateInfo, error) {
	release, err := s.githubClient.FetchLatestRelease(ctx, githubRepo)
	if err != nil {
		return nil, err
	}
	if release == nil {
		return nil, fmt.Errorf("empty release response from GitHub")
	}

	latestVersion := strings.TrimPrefix(release.TagName, "v")

	assets := make([]Asset, len(release.Assets))
	for i, a := range release.Assets {
		assets[i] = Asset{
			Name:        a.Name,
			DownloadURL: a.BrowserDownloadURL,
			Size:        a.Size,
		}
	}

	return &UpdateInfo{
		CurrentVersion: s.currentVersion,
		LatestVersion:  latestVersion,
		HasUpdate:      compareVersions(s.currentVersion, latestVersion) < 0,
		ReleaseInfo: &ReleaseInfo{
			Name:        release.Name,
			Body:        release.Body,
			PublishedAt: release.PublishedAt,
			HTMLURL:     release.HTMLURL,
			Assets:      assets,
		},
		Cached:    false,
		BuildType: s.buildType,
	}, nil
}

func (s *UpdateService) downloadFile(ctx context.Context, downloadURL, dest string) error {
	return s.githubClient.DownloadFile(ctx, downloadURL, dest, maxDownloadSize)
}

func (s *UpdateService) getArchiveName() string {
	osName := runtime.GOOS
	arch := runtime.GOARCH
	return fmt.Sprintf("%s_%s", osName, arch)
}

// validateDownloadURL checks if the URL is from an allowed domain
// SECURITY: This prevents SSRF and ensures downloads only come from trusted GitHub domains
func validateDownloadURL(rawURL string) error {
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}

	// Must be HTTPS
	if parsedURL.Scheme != "https" {
		return fmt.Errorf("only HTTPS URLs are allowed")
	}

	// Reject embedded credentials in download URLs
	if parsedURL.User != nil {
		return fmt.Errorf("download URL must not contain credentials")
	}

	// Check against allowed hosts
	host := strings.ToLower(parsedURL.Host)
	// GitHub release URLs can be from github.com, objects.githubusercontent.com, or release-assets.githubusercontent.com
	if !isAllowedDownloadHost(host) {
		return fmt.Errorf("download from untrusted host: %s", host)
	}

	return nil
}

func isAllowedDownloadHost(host string) bool {
	if host == "" {
		return false
	}
	for _, allowed := range allowedUpdateDownloadHosts {
		if host == allowed || strings.HasSuffix(host, "."+allowed) {
			return true
		}
	}
	return false
}

func archiveFilenameFromURL(rawURL string) string {
	if parsed, err := url.Parse(rawURL); err == nil && parsed.Path != "" {
		base := filepath.Base(parsed.Path)
		if base != "" && base != "." && base != "/" {
			return base
		}
	}
	base := filepath.Base(rawURL)
	if base == "" || base == "." || base == "/" {
		return "sub2api-update-archive"
	}
	return base
}

func (s *UpdateService) executablePath() (string, error) {
	if s.resolveExePath != nil {
		return s.resolveExePath()
	}
	return defaultResolveExecutablePath()
}

func defaultResolveExecutablePath() (string, error) {
	exePath, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("failed to get executable path: %w", err)
	}
	exePath, err = filepath.EvalSymlinks(exePath)
	if err != nil {
		return "", fmt.Errorf("failed to resolve symlinks: %w", err)
	}
	return exePath, nil
}

func wrapUpdateCheckError(err error) error {
	var appErr *infraerrors.ApplicationError
	if errors.As(err, &appErr) {
		return err
	}
	return infraerrors.ServiceUnavailable(
		"UPDATE_CHECK_FAILED",
		fmt.Sprintf("failed to check for updates: %s", sanitizeUpdateErrorDetail(err.Error())),
	).WithCause(err)
}

func wrapUpdateFilesystemError(permReason, fallbackReason, action, targetDir string, err error) *infraerrors.ApplicationError {
	detail := sanitizeUpdateErrorDetail(err.Error())
	if errors.Is(err, os.ErrPermission) {
		return infraerrors.Forbidden(
			permReason,
			fmt.Sprintf("%s (permission denied; ensure service user has write permission to %s): %s", action, targetDir, detail),
		).WithCause(err)
	}
	return infraerrors.InternalServer(
		fallbackReason,
		fmt.Sprintf("%s: %s", action, detail),
	).WithCause(err)
}

func isTimeoutError(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout()
}

func wrapUpdateDownloadError(stage string, err error) *infraerrors.ApplicationError {
	detail := sanitizeUpdateErrorDetail(err.Error())
	if isTimeoutError(err) {
		return infraerrors.GatewayTimeout(
			"UPDATE_DOWNLOAD_TIMEOUT",
			fmt.Sprintf("%s timed out: %s", stage, detail),
		).WithCause(err)
	}
	return infraerrors.ServiceUnavailable(
		"UPDATE_DOWNLOAD_FAILED",
		fmt.Sprintf("%s failed: %s", stage, detail),
	).WithCause(err)
}

func wrapUpdateChecksumError(err error) *infraerrors.ApplicationError {
	if errors.Is(err, errChecksumDownload) {
		return wrapUpdateDownloadError("checksum download", err)
	}
	return infraerrors.InternalServer(
		"UPDATE_CHECKSUM_FAILED",
		fmt.Sprintf("checksum verification failed: %s", sanitizeUpdateErrorDetail(err.Error())),
	).WithCause(err)
}

// sanitizeUpdateErrorDetail strips credentials, presigned query strings, and tokens
// from error details before exposing them in admin-facing ApplicationError messages.
func sanitizeUpdateErrorDetail(raw string) string {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" {
		return "unknown error"
	}
	cleaned = reUpdateURLUserInfo.ReplaceAllString(cleaned, "${1}***@")
	cleaned = reUpdateURLQueryString.ReplaceAllString(cleaned, "$1")
	cleaned = reUpdateBearerToken.ReplaceAllString(cleaned, "Bearer ***")
	cleaned = reUpdateGitHubToken.ReplaceAllString(cleaned, "gh***")
	cleaned = logredact.RedactText(
		cleaned,
		"token",
		"secret",
		"api_key",
		"apikey",
		"proxy",
		"authorization",
		"sig",
		"signature",
		"jwt",
		"credential",
		"x-amz-signature",
		"x-amz-credential",
		"x-amz-security-token",
	)
	cleaned = strings.Join(strings.Fields(cleaned), " ")
	runes := []rune(cleaned)
	if len(runes) > maxUpdateErrorDetailLen {
		return string(runes[:maxUpdateErrorDetailLen]) + "..."
	}
	return cleaned
}

func (s *UpdateService) verifyChecksum(ctx context.Context, filePath, checksumURL string) error {
	// Download checksums file
	checksumData, err := s.githubClient.FetchChecksumFile(ctx, checksumURL)
	if err != nil {
		return fmt.Errorf("%w: %w", errChecksumDownload, err)
	}

	// Calculate file hash
	f, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	actualHash := hex.EncodeToString(h.Sum(nil))

	// Find expected hash in checksums file
	fileName := filepath.Base(filePath)
	scanner := bufio.NewScanner(strings.NewReader(string(checksumData)))
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Fields(line)
		if len(parts) == 2 && parts[1] == fileName {
			if parts[0] == actualHash {
				return nil
			}
			return fmt.Errorf("checksum mismatch: expected %s, got %s", parts[0], actualHash)
		}
	}

	return fmt.Errorf("checksum not found for %s", fileName)
}

func (s *UpdateService) extractBinary(archivePath, destPath string) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	var reader io.Reader = f

	// Handle gzip compression
	if strings.HasSuffix(archivePath, ".gz") || strings.HasSuffix(archivePath, ".tar.gz") || strings.HasSuffix(archivePath, ".tgz") {
		gzr, err := gzip.NewReader(f)
		if err != nil {
			return err
		}
		defer func() { _ = gzr.Close() }()
		reader = gzr
	}

	// Handle tar archive
	if strings.Contains(archivePath, ".tar") {
		tr := tar.NewReader(reader)
		for {
			hdr, err := tr.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				return err
			}

			// SECURITY: Prevent Zip Slip / Path Traversal attack
			// Only allow files with safe base names, no directory traversal
			baseName := filepath.Base(hdr.Name)

			// Check for path traversal attempts
			if strings.Contains(hdr.Name, "..") {
				return fmt.Errorf("path traversal attempt detected: %s", hdr.Name)
			}

			// Validate the entry is a regular file
			if hdr.Typeflag != tar.TypeReg {
				continue // Skip directories and special files
			}

			// Only extract the specific binary we need
			if baseName == "sub2api" || baseName == "sub2api.exe" {
				// Additional security: limit file size (max 500MB)
				const maxBinarySize = 500 * 1024 * 1024
				if hdr.Size > maxBinarySize {
					return fmt.Errorf("binary too large: %d bytes (max %d)", hdr.Size, maxBinarySize)
				}

				out, err := os.Create(destPath)
				if err != nil {
					return err
				}

				// Use LimitReader to prevent decompression bombs
				limited := io.LimitReader(tr, maxBinarySize)
				if _, err := io.Copy(out, limited); err != nil {
					_ = out.Close()
					return err
				}
				if err := out.Close(); err != nil {
					return err
				}
				return nil
			}
		}
		return fmt.Errorf("binary not found in archive")
	}

	// Direct copy for non-tar files (with size limit)
	const maxBinarySize = 500 * 1024 * 1024
	out, err := os.Create(destPath)
	if err != nil {
		return err
	}

	limited := io.LimitReader(reader, maxBinarySize)
	if _, err := io.Copy(out, limited); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

func (s *UpdateService) getFromCache(ctx context.Context) (*UpdateInfo, error) {
	data, err := s.cache.GetUpdateInfo(ctx)
	if err != nil {
		return nil, err
	}

	var cached struct {
		Latest      string       `json:"latest"`
		ReleaseInfo *ReleaseInfo `json:"release_info"`
		Timestamp   int64        `json:"timestamp"`
	}
	if err := json.Unmarshal([]byte(data), &cached); err != nil {
		return nil, err
	}

	if time.Now().Unix()-cached.Timestamp > updateCacheTTL {
		return nil, fmt.Errorf("cache expired")
	}

	return &UpdateInfo{
		CurrentVersion: s.currentVersion,
		LatestVersion:  cached.Latest,
		HasUpdate:      compareVersions(s.currentVersion, cached.Latest) < 0,
		ReleaseInfo:    cached.ReleaseInfo,
		Cached:         true,
		BuildType:      s.buildType,
	}, nil
}

func (s *UpdateService) saveToCache(ctx context.Context, info *UpdateInfo) {
	cacheData := struct {
		Latest      string       `json:"latest"`
		ReleaseInfo *ReleaseInfo `json:"release_info"`
		Timestamp   int64        `json:"timestamp"`
	}{
		Latest:      info.LatestVersion,
		ReleaseInfo: info.ReleaseInfo,
		Timestamp:   time.Now().Unix(),
	}

	data, _ := json.Marshal(cacheData)
	_ = s.cache.SetUpdateInfo(ctx, string(data), time.Duration(updateCacheTTL)*time.Second)
}

// compareVersions compares two semantic versions
func compareVersions(current, latest string) int {
	currentParts := parseVersion(current)
	latestParts := parseVersion(latest)

	for i := 0; i < 3; i++ {
		if currentParts[i] < latestParts[i] {
			return -1
		}
		if currentParts[i] > latestParts[i] {
			return 1
		}
	}
	return 0
}

func parseVersion(v string) [3]int {
	v = strings.TrimPrefix(v, "v")
	if idx := strings.IndexByte(v, '-'); idx != -1 {
		v = v[:idx]
	}
	parts := strings.Split(v, ".")
	result := [3]int{0, 0, 0}
	for i := 0; i < len(parts) && i < 3; i++ {
		if parsed, err := strconv.Atoi(parts[i]); err == nil {
			result[i] = parsed
		}
	}
	return result
}

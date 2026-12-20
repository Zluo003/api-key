package service

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"
)

type updateServiceCacheStub struct {
	data string
}

func (s *updateServiceCacheStub) GetUpdateInfo(context.Context) (string, error) {
	if s.data == "" {
		return "", errors.New("cache miss")
	}
	return s.data, nil
}

func (s *updateServiceCacheStub) SetUpdateInfo(_ context.Context, data string, _ time.Duration) error {
	s.data = data
	return nil
}

type updateServiceGitHubClientStub struct {
	release        *GitHubRelease
	latestErr      error
	recentReleases []*GitHubRelease
	recentErr      error
	lastLatestRepo string
	lastRecentRepo string
	downloadFn     func(ctx context.Context, url, dest string, maxSize int64) error
	checksumFn     func(ctx context.Context, url string) ([]byte, error)
}

func (s *updateServiceGitHubClientStub) FetchLatestRelease(_ context.Context, repo string) (*GitHubRelease, error) {
	s.lastLatestRepo = repo
	return s.release, s.latestErr
}

func (s *updateServiceGitHubClientStub) FetchRecentReleases(_ context.Context, repo string, _ int) ([]*GitHubRelease, error) {
	s.lastRecentRepo = repo
	return s.recentReleases, s.recentErr
}

func (s *updateServiceGitHubClientStub) DownloadFile(ctx context.Context, url, dest string, maxSize int64) error {
	if s.downloadFn != nil {
		return s.downloadFn(ctx, url, dest, maxSize)
	}
	panic("DownloadFile should not be called when no update is available")
}

func (s *updateServiceGitHubClientStub) FetchChecksumFile(ctx context.Context, url string) ([]byte, error) {
	if s.checksumFn != nil {
		return s.checksumFn(ctx, url)
	}
	panic("FetchChecksumFile should not be called when no update is available")
}

func platformArchiveName() string {
	return fmt.Sprintf("sub2api_0.2.32_%s_%s.tar.gz", runtime.GOOS, runtime.GOARCH)
}

func buildTestTarGz(t *testing.T, entryName string, content []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gzw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gzw)
	require.NoError(t, tw.WriteHeader(&tar.Header{
		Name:     entryName,
		Mode:     0o755,
		Size:     int64(len(content)),
		Typeflag: tar.TypeReg,
	}))
	_, err := tw.Write(content)
	require.NoError(t, err)
	require.NoError(t, tw.Close())
	require.NoError(t, gzw.Close())
	return buf.Bytes()
}

func requireApplicationError(t *testing.T, err error) *infraerrors.ApplicationError {
	t.Helper()
	require.Error(t, err)
	var appErr *infraerrors.ApplicationError
	require.ErrorAs(t, err, &appErr, "expected *infraerrors.ApplicationError, got %T: %v", err, err)
	require.NotEmpty(t, appErr.Reason)
	require.NotEmpty(t, appErr.Message)
	require.NotEqual(t, infraerrors.UnknownMessage, appErr.Message)
	return appErr
}

func TestUpdateServicePerformUpdateNoUpdateReturnsSentinel(t *testing.T) {
	svc := NewUpdateService(
		&updateServiceCacheStub{},
		&updateServiceGitHubClientStub{
			release: &GitHubRelease{
				TagName: "v0.1.132",
				Name:    "v0.1.132",
			},
		},
		"0.1.132",
		"release",
	)

	err := svc.PerformUpdate(context.Background())

	require.Error(t, err)
	require.True(t, errors.Is(err, ErrNoUpdateAvailable))
	require.ErrorIs(t, err, ErrNoUpdateAvailable)
}

func newRollbackTestService(current string, releases []*GitHubRelease) *UpdateService {
	return NewUpdateService(
		&updateServiceCacheStub{},
		&updateServiceGitHubClientStub{recentReleases: releases},
		current,
		"release",
	)
}

func TestUpdateServiceListRollbackVersionsFiltersAndCaps(t *testing.T) {
	releases := []*GitHubRelease{
		{TagName: "v0.1.148", PublishedAt: "2026-07-09T00:00:00Z"},                       // newer than current: excluded
		{TagName: "v0.1.147", PublishedAt: "2026-07-08T00:00:00Z"},                       // current: excluded
		{TagName: "v0.1.146-rc1", PublishedAt: "2026-07-07T12:00:00Z", Prerelease: true}, // prerelease: excluded
		{TagName: "v0.1.146", PublishedAt: "2026-07-07T00:00:00Z"},
		{TagName: "v0.1.145", PublishedAt: "2026-07-06T00:00:00Z", Draft: true}, // draft: excluded
		{TagName: "v0.1.144", PublishedAt: "2026-07-05T00:00:00Z"},
		{TagName: "v0.1.144", PublishedAt: "2026-07-05T00:00:00Z"}, // duplicate: excluded
		{TagName: "v0.1.143", PublishedAt: "2026-07-04T00:00:00Z"},
		{TagName: "v0.1.142", PublishedAt: "2026-07-03T00:00:00Z"}, // beyond cap of 3: excluded
	}
	svc := newRollbackTestService("0.1.147", releases)

	versions, err := svc.ListRollbackVersions(context.Background())

	require.NoError(t, err)
	require.Len(t, versions, 3)
	require.Equal(t, "0.1.146", versions[0].Version)
	require.Equal(t, "0.1.144", versions[1].Version)
	require.Equal(t, "0.1.143", versions[2].Version)
}

func TestUpdateServiceListRollbackVersionsSortsUnorderedInput(t *testing.T) {
	releases := []*GitHubRelease{
		{TagName: "v0.1.144"},
		{TagName: "v0.1.146"},
		{TagName: "v0.1.145"},
	}
	svc := newRollbackTestService("0.1.147", releases)

	versions, err := svc.ListRollbackVersions(context.Background())

	require.NoError(t, err)
	require.Len(t, versions, 3)
	require.Equal(t, "0.1.146", versions[0].Version)
	require.Equal(t, "0.1.145", versions[1].Version)
	require.Equal(t, "0.1.144", versions[2].Version)
}

func TestUpdateServiceListRollbackVersionsEmptyWhenNoneOlder(t *testing.T) {
	releases := []*GitHubRelease{
		{TagName: "v0.1.147"},
		{TagName: "v0.1.148"},
	}
	svc := newRollbackTestService("0.1.147", releases)

	versions, err := svc.ListRollbackVersions(context.Background())

	require.NoError(t, err)
	require.Empty(t, versions)
}

func TestUpdateServiceListRollbackVersionsPropagatesFetchError(t *testing.T) {
	svc := NewUpdateService(
		&updateServiceCacheStub{},
		&updateServiceGitHubClientStub{recentErr: errors.New("github unavailable")},
		"0.1.147",
		"release",
	)

	_, err := svc.ListRollbackVersions(context.Background())

	require.Error(t, err)
	require.Contains(t, err.Error(), "github unavailable")
}

func TestUpdateServiceRollbackToVersionRejectsDisallowedTargets(t *testing.T) {
	releases := []*GitHubRelease{
		{TagName: "v0.1.148"},
		{TagName: "v0.1.147"},
		{TagName: "v0.1.146"},
		{TagName: "v0.1.145"},
		{TagName: "v0.1.144"},
		{TagName: "v0.1.143"},
		{TagName: "v0.1.142"},
	}
	svc := newRollbackTestService("0.1.147", releases)

	for _, target := range []string{
		"",         // empty
		"0.1.147",  // current version
		"v0.1.147", // current version with prefix
		"0.1.148",  // newer than current
		"0.1.142",  // older than the 3 most recent
		"9.9.9",    // nonexistent
	} {
		err := svc.RollbackToVersion(context.Background(), target)
		require.ErrorIs(t, err, ErrRollbackVersionNotAllowed, "target %q should be rejected", target)
	}
}

func TestUpdateServiceRollbackToVersionAcceptsVPrefix(t *testing.T) {
	// No platform asset in the release: the target passes the allowlist check
	// and fails later at asset lookup, proving the version itself was accepted.
	releases := []*GitHubRelease{
		{TagName: "v0.1.147"},
		{TagName: "v0.1.146"},
	}
	svc := newRollbackTestService("0.1.147", releases)

	err := svc.RollbackToVersion(context.Background(), "v0.1.146")

	appErr := requireApplicationError(t, err)
	require.NotErrorIs(t, err, ErrRollbackVersionNotAllowed)
	require.Equal(t, int32(http.StatusNotFound), appErr.Code)
	require.Equal(t, "UPDATE_ASSET_NOT_FOUND", appErr.Reason)
	require.Contains(t, appErr.Message, "no compatible release found")
	require.Contains(t, err.Error(), "no compatible release found")
}

func TestUpdateServiceUsesConfiguredGitHubRepo(t *testing.T) {
	stub := &updateServiceGitHubClientStub{
		release: &GitHubRelease{
			TagName: "v0.2.0",
			Name:    "Sub2API 0.2.0",
			HTMLURL: "https://github.com/Zluo003/api-key/releases/tag/v0.2.0",
		},
		recentReleases: []*GitHubRelease{
			{TagName: "v0.1.9", HTMLURL: "https://github.com/Zluo003/api-key/releases/tag/v0.1.9"},
		},
	}
	svc := NewUpdateService(&updateServiceCacheStub{}, stub, "0.1.10", "release")

	info, err := svc.CheckUpdate(context.Background(), true)
	require.NoError(t, err)
	require.True(t, info.HasUpdate)
	require.Equal(t, "Zluo003/api-key", stub.lastLatestRepo)

	versions, err := svc.ListRollbackVersions(context.Background())
	require.NoError(t, err)
	require.Len(t, versions, 1)
	require.Equal(t, "Zluo003/api-key", stub.lastRecentRepo)
}

func TestAllowedAssetHostValidation(t *testing.T) {
	allowedURLs := []string{
		"https://github.com/Zluo003/api-key/releases/download/v0.2.32/sub2api_linux_amd64.tar.gz",
		"https://api.github.com/repos/Zluo003/api-key/releases/latest",
		"https://objects.githubusercontent.com/github-production-release-asset/asset.tar.gz",
		"https://release-assets.githubusercontent.com/github-production-release-asset/asset.tar.gz?jwt=token&sig=abc",
		"https://edge.release-assets.githubusercontent.com/asset.tar.gz",
		"https://Release-Assets.GitHubUserContent.com/asset.tar.gz",
	}
	for _, rawURL := range allowedURLs {
		require.NoError(t, validateDownloadURL(rawURL), "expected URL to be allowed: %s", rawURL)
	}

	rejectedURLs := []string{
		"http://release-assets.githubusercontent.com/asset.tar.gz",
		"https://user:pass@release-assets.githubusercontent.com/asset.tar.gz",
		"https://evil-release-assets.githubusercontent.com/asset.tar.gz",
		"https://release-assets.githubusercontent.com.evil.com/asset.tar.gz",
		"https://example.com/sub2api_linux_amd64.tar.gz",
		"https://github.com:8443/Zluo003/api-key/releases/download/v0.2.32/asset.tar.gz",
		"file:///app/sub2api",
	}
	for _, rawURL := range rejectedURLs {
		require.Error(t, validateDownloadURL(rawURL), "expected URL to be rejected: %s", rawURL)
	}
}

func TestUpdateServicePerformUpdateReleaseInfoNilReturnsAppError(t *testing.T) {
	t.Run("cached update with nil release_info does not panic", func(t *testing.T) {
		rawCache, err := json.Marshal(struct {
			Latest      string       `json:"latest"`
			ReleaseInfo *ReleaseInfo `json:"release_info"`
			Timestamp   int64        `json:"timestamp"`
		}{
			Latest:      "0.2.32",
			ReleaseInfo: nil,
			Timestamp:   time.Now().Unix(),
		})
		require.NoError(t, err)

		svc := NewUpdateService(
			&updateServiceCacheStub{data: string(rawCache)},
			&updateServiceGitHubClientStub{latestErr: errors.New("github rate limited")},
			"0.2.31",
			"release",
		)

		err = svc.PerformUpdate(context.Background())

		appErr := requireApplicationError(t, err)
		require.Equal(t, int32(http.StatusServiceUnavailable), appErr.Code)
		require.Equal(t, "UPDATE_RELEASE_INFO_MISSING", appErr.Reason)
		require.Contains(t, appErr.Message, "release metadata is missing")
	})

	t.Run("github fetch error without cache returns AppError and redacts proxy credentials", func(t *testing.T) {
		svc := NewUpdateService(
			&updateServiceCacheStub{},
			&updateServiceGitHubClientStub{
				latestErr: errors.New("proxyconnect tcp: http://alice:supersecret@proxy.internal:8080: connection refused"),
			},
			"0.2.31",
			"release",
		)

		err := svc.PerformUpdate(context.Background())

		appErr := requireApplicationError(t, err)
		require.NotErrorIs(t, err, ErrNoUpdateAvailable)
		require.Equal(t, int32(http.StatusServiceUnavailable), appErr.Code)
		require.Equal(t, "UPDATE_FETCH_RELEASE_FAILED", appErr.Reason)
		require.Contains(t, appErr.Message, "connection refused")
		require.NotContains(t, appErr.Message, "alice")
		require.NotContains(t, appErr.Message, "supersecret")
	})
}

func TestUpdateServicePerformUpdateFailureReturnsClearAppError(t *testing.T) {
	archiveName := platformArchiveName()

	t.Run("untrusted download URL", func(t *testing.T) {
		svc := NewUpdateService(
			&updateServiceCacheStub{},
			&updateServiceGitHubClientStub{
				release: &GitHubRelease{
					TagName: "v0.2.32",
					Assets: []GitHubAsset{
						{Name: archiveName, BrowserDownloadURL: "https://evil.example.com/" + archiveName},
					},
				},
			},
			"0.2.31",
			"release",
		)

		err := svc.PerformUpdate(context.Background())
		appErr := requireApplicationError(t, err)
		require.Equal(t, int32(http.StatusForbidden), appErr.Code)
		require.Equal(t, "UPDATE_UNTRUSTED_DOWNLOAD_URL", appErr.Reason)
		require.Contains(t, appErr.Message, "untrusted host")
	})

	t.Run("directory permission denied", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("skipping permission test when running as root")
		}
		roDir := t.TempDir()
		exePath := filepath.Join(roDir, "sub2api")
		require.NoError(t, os.WriteFile(exePath, []byte("old-binary"), 0o755))
		require.NoError(t, os.Chmod(roDir, 0o555))
		t.Cleanup(func() {
			_ = os.Chmod(roDir, 0o755)
		})

		svc := NewUpdateService(
			&updateServiceCacheStub{},
			&updateServiceGitHubClientStub{
				release: &GitHubRelease{
					TagName: "v0.2.32",
					Assets: []GitHubAsset{
						{Name: archiveName, BrowserDownloadURL: "https://release-assets.githubusercontent.com/releases/" + archiveName},
					},
				},
			},
			"0.2.31",
			"release",
		)
		svc.resolveExePath = func() (string, error) { return exePath, nil }

		err := svc.PerformUpdate(context.Background())
		appErr := requireApplicationError(t, err)
		require.Equal(t, int32(http.StatusForbidden), appErr.Code)
		require.Equal(t, "UPDATE_DIR_NOT_WRITABLE", appErr.Reason)
		require.Contains(t, appErr.Message, "permission denied")
	})

	t.Run("download error redacts credentials, query signatures, and tokens", func(t *testing.T) {
		tmpDir := t.TempDir()
		exePath := filepath.Join(tmpDir, "sub2api")
		require.NoError(t, os.WriteFile(exePath, []byte("old-binary"), 0o755))

		svc := NewUpdateService(
			&updateServiceCacheStub{},
			&updateServiceGitHubClientStub{
				release: &GitHubRelease{
					TagName: "v0.2.32",
					Assets: []GitHubAsset{
						{Name: archiveName, BrowserDownloadURL: "https://release-assets.githubusercontent.com/releases/" + archiveName},
					},
				},
				downloadFn: func(context.Context, string, string, int64) error {
					return errors.New(`Get "https://release-assets.githubusercontent.com/releases/a.tar.gz?jwt=eyJsecret&sig=topsig": proxyconnect tcp: http://proxyuser:proxypass@10.0.0.2:8080: token=ghp_1234567890abcdef connection reset`)
				},
			},
			"0.2.31",
			"release",
		)
		svc.resolveExePath = func() (string, error) { return exePath, nil }

		err := svc.PerformUpdate(context.Background())
		appErr := requireApplicationError(t, err)
		require.Equal(t, int32(http.StatusServiceUnavailable), appErr.Code)
		require.Equal(t, "UPDATE_DOWNLOAD_FAILED", appErr.Reason)
		require.Contains(t, appErr.Message, "download failed")
		require.Contains(t, appErr.Message, "connection reset")
		require.NotContains(t, appErr.Message, "eyJsecret")
		require.NotContains(t, appErr.Message, "topsig")
		require.NotContains(t, appErr.Message, "proxyuser")
		require.NotContains(t, appErr.Message, "proxypass")
		require.NotContains(t, appErr.Message, "ghp_1234567890abcdef")
	})

	t.Run("download timeout", func(t *testing.T) {
		tmpDir := t.TempDir()
		exePath := filepath.Join(tmpDir, "sub2api")
		require.NoError(t, os.WriteFile(exePath, []byte("old-binary"), 0o755))

		svc := NewUpdateService(
			&updateServiceCacheStub{},
			&updateServiceGitHubClientStub{
				release: &GitHubRelease{
					TagName: "v0.2.32",
					Assets: []GitHubAsset{
						{Name: archiveName, BrowserDownloadURL: "https://github.com/Zluo003/api-key/releases/download/v0.2.32/" + archiveName},
					},
				},
				downloadFn: func(context.Context, string, string, int64) error {
					return fmt.Errorf("request aborted: %w", context.DeadlineExceeded)
				},
			},
			"0.2.31",
			"release",
		)
		svc.resolveExePath = func() (string, error) { return exePath, nil }

		err := svc.PerformUpdate(context.Background())
		appErr := requireApplicationError(t, err)
		require.Equal(t, int32(http.StatusGatewayTimeout), appErr.Code)
		require.Equal(t, "UPDATE_DOWNLOAD_TIMEOUT", appErr.Reason)
		require.Contains(t, appErr.Message, "timed out")
	})

	t.Run("checksum verification failed", func(t *testing.T) {
		tmpDir := t.TempDir()
		exePath := filepath.Join(tmpDir, "sub2api")
		require.NoError(t, os.WriteFile(exePath, []byte("old-binary"), 0o755))
		archiveBytes := buildTestTarGz(t, "sub2api", []byte("new-binary"))

		svc := NewUpdateService(
			&updateServiceCacheStub{},
			&updateServiceGitHubClientStub{
				release: &GitHubRelease{
					TagName: "v0.2.32",
					Assets: []GitHubAsset{
						{Name: archiveName, BrowserDownloadURL: "https://release-assets.githubusercontent.com/releases/" + archiveName + "?jwt=signed"},
						{Name: "checksums.txt", BrowserDownloadURL: "https://github.com/Zluo003/api-key/releases/download/v0.2.32/checksums.txt"},
					},
				},
				downloadFn: func(_ context.Context, _ string, dest string, _ int64) error {
					return os.WriteFile(dest, archiveBytes, 0o600)
				},
				checksumFn: func(context.Context, string) ([]byte, error) {
					return []byte("deadbeef  " + archiveName + "\n"), nil
				},
			},
			"0.2.31",
			"release",
		)
		svc.resolveExePath = func() (string, error) { return exePath, nil }

		err := svc.PerformUpdate(context.Background())
		appErr := requireApplicationError(t, err)
		require.Equal(t, int32(http.StatusInternalServerError), appErr.Code)
		require.Equal(t, "UPDATE_CHECKSUM_FAILED", appErr.Reason)
		require.Contains(t, appErr.Message, "checksum mismatch")
	})

	t.Run("extraction failed on corrupted archive", func(t *testing.T) {
		tmpDir := t.TempDir()
		exePath := filepath.Join(tmpDir, "sub2api")
		require.NoError(t, os.WriteFile(exePath, []byte("old-binary"), 0o755))

		svc := NewUpdateService(
			&updateServiceCacheStub{},
			&updateServiceGitHubClientStub{
				release: &GitHubRelease{
					TagName: "v0.2.32",
					Assets: []GitHubAsset{
						{Name: archiveName, BrowserDownloadURL: "https://github.com/Zluo003/api-key/releases/download/v0.2.32/" + archiveName},
					},
				},
				downloadFn: func(_ context.Context, _ string, dest string, _ int64) error {
					return os.WriteFile(dest, []byte("not-a-valid-gzip"), 0o600)
				},
			},
			"0.2.31",
			"release",
		)
		svc.resolveExePath = func() (string, error) { return exePath, nil }

		err := svc.PerformUpdate(context.Background())
		appErr := requireApplicationError(t, err)
		require.Equal(t, int32(http.StatusInternalServerError), appErr.Code)
		require.Equal(t, "UPDATE_EXTRACT_FAILED", appErr.Reason)
		require.Contains(t, appErr.Message, "extraction failed")
	})
}

func TestUpdateServicePerformUpdateAndRollbackEndToEnd(t *testing.T) {
	tmpDir := t.TempDir()
	exePath := filepath.Join(tmpDir, "sub2api")
	require.NoError(t, os.WriteFile(exePath, []byte("v0.2.31-binary"), 0o755))

	archiveName := platformArchiveName()
	archiveBytes := buildTestTarGz(t, "sub2api", []byte("v0.2.32-binary"))
	sum := sha256.Sum256(archiveBytes)
	checksumContent := fmt.Sprintf("%s  %s\n", hex.EncodeToString(sum[:]), archiveName)

	svc := NewUpdateService(
		&updateServiceCacheStub{},
		&updateServiceGitHubClientStub{
			release: &GitHubRelease{
				TagName: "v0.2.32",
				Assets: []GitHubAsset{
					{
						Name:               archiveName,
						BrowserDownloadURL: "https://release-assets.githubusercontent.com/github-production-release-asset/" + archiveName + "?jwt=signed-token",
					},
					{
						Name:               "checksums.txt",
						BrowserDownloadURL: "https://release-assets.githubusercontent.com/github-production-release-asset/checksums.txt?jwt=signed-token",
					},
				},
			},
			downloadFn: func(_ context.Context, _ string, dest string, _ int64) error {
				return os.WriteFile(dest, archiveBytes, 0o600)
			},
			checksumFn: func(context.Context, string) ([]byte, error) {
				return []byte(checksumContent), nil
			},
		},
		"0.2.31",
		"release",
	)
	svc.resolveExePath = func() (string, error) { return exePath, nil }

	require.NoError(t, svc.PerformUpdate(context.Background()))

	gotNew, err := os.ReadFile(exePath)
	require.NoError(t, err)
	require.Equal(t, "v0.2.32-binary", string(gotNew))

	gotBackup, err := os.ReadFile(exePath + ".backup")
	require.NoError(t, err)
	require.Equal(t, "v0.2.31-binary", string(gotBackup))

	require.NoError(t, svc.Rollback())

	gotRestored, err := os.ReadFile(exePath)
	require.NoError(t, err)
	require.Equal(t, "v0.2.31-binary", string(gotRestored))
}

func TestRollbackReturnsAppErrorOnFailure(t *testing.T) {
	t.Run("missing backup returns NotFound AppError", func(t *testing.T) {
		tmpDir := t.TempDir()
		exePath := filepath.Join(tmpDir, "sub2api")
		require.NoError(t, os.WriteFile(exePath, []byte("current-binary"), 0o755))

		svc := NewUpdateService(&updateServiceCacheStub{}, &updateServiceGitHubClientStub{}, "0.2.32", "release")
		svc.resolveExePath = func() (string, error) { return exePath, nil }

		err := svc.Rollback()
		appErr := requireApplicationError(t, err)
		require.Equal(t, int32(http.StatusNotFound), appErr.Code)
		require.Equal(t, "ROLLBACK_BACKUP_NOT_FOUND", appErr.Reason)
		require.Contains(t, appErr.Message, "no backup found")

		statusCode, status := infraerrors.ToHTTP(err)
		require.Equal(t, http.StatusNotFound, statusCode)
		require.Equal(t, "ROLLBACK_BACKUP_NOT_FOUND", status.Reason)
		require.Contains(t, status.Message, "no backup found")
	})

	t.Run("read-only directory returns Forbidden AppError", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("skipping permission test when running as root")
		}
		roDir := t.TempDir()
		exePath := filepath.Join(roDir, "sub2api")
		require.NoError(t, os.WriteFile(exePath, []byte("current-binary"), 0o755))
		require.NoError(t, os.WriteFile(exePath+".backup", []byte("backup-binary"), 0o755))
		require.NoError(t, os.Chmod(roDir, 0o555))
		t.Cleanup(func() {
			_ = os.Chmod(roDir, 0o755)
		})

		svc := NewUpdateService(&updateServiceCacheStub{}, &updateServiceGitHubClientStub{}, "0.2.32", "release")
		svc.resolveExePath = func() (string, error) { return exePath, nil }

		err := svc.Rollback()
		appErr := requireApplicationError(t, err)
		require.Equal(t, int32(http.StatusForbidden), appErr.Code)
		require.Equal(t, "ROLLBACK_DIR_NOT_WRITABLE", appErr.Reason)
		require.Contains(t, appErr.Message, "permission denied")
	})
}

package middleware

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIsAsyncImageTaskRead_CoversAllAsyncMediaReadAndContentEndpoints(t *testing.T) {
	allowedGET := []string{
		"/v1/videos/task_123",
		"/v1/videos/task_123/content",
		"/videos/task_123",
		"/videos/task_123/content",
		"/v1/video/generations/task_123",
		"/video/generations/task_123",
		"/api/v3/contents/generations/tasks",
		"/v3/contents/generations/tasks",
		"/v1/contents/generations/tasks",
		"/contents/generations/tasks",
		"/api/v3/contents/generations/tasks/task_123",
		"/v3/contents/generations/tasks/task_123",
		"/v1/contents/generations/tasks/task_123",
		"/contents/generations/tasks/task_123",
		"/v1/audio/tasks/task_123",
		"/v1/audio/tasks/task_123/content",
		"/audio/tasks/task_123",
		"/audio/tasks/task_123/content",
		"/v1/images/tasks/task_123",
		"/images/tasks/task_123",
		"/v1/images/generations/task_123",
		"/images/generations/task_123",
		"/v1/images/task_123/content",
		"/images/task_123/content",
		"/v1/tasks/task_123",
		"/tasks/task_123",
	}
	for _, p := range allowedGET {
		require.Truef(t, isAsyncImageTaskRead(http.MethodGet, p), "GET %s should skip billing check", p)
		require.Falsef(t, isAsyncImageTaskRead(http.MethodPost, p), "POST %s must NOT skip billing check", p)
	}

	mustBill := []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/v1/videos"},
		{http.MethodPost, "/v1/video/generations"},
		{http.MethodPost, "/api/v3/contents/generations/tasks"},
		{http.MethodPost, "/v3/contents/generations/tasks"},
		{http.MethodPost, "/v1/contents/generations/tasks"},
		{http.MethodPost, "/contents/generations/tasks"},
		{http.MethodPost, "/v1/audio/generations"},
		{http.MethodPost, "/v1/images/tasks"},
		{http.MethodPost, "/v1/images/generations"},
		{http.MethodPost, "/v1/images/edits"},
		{http.MethodPost, "/v1/media/upload-presign"},
		{http.MethodGet, "/v1/models"},
		{http.MethodGet, "/v1/images/batches"},
	}
	for _, tc := range mustBill {
		require.Falsef(t, isAsyncImageTaskRead(tc.method, tc.path), "%s %s must NOT skip billing check", tc.method, tc.path)
	}
}

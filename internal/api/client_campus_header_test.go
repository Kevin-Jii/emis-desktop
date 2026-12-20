package api

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestClientCampusHeader 验证当前院区透传 X-Campus-ID（三期平台数据
// 隔离），清零后不再传头，兼容旧后端。
func TestClientCampusHeader(t *testing.T) {
	var gotHeader string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Get("X-Campus-ID")
		io.WriteString(w, `{"code":200,"message":"success","data":[]}`)
	}))
	defer server.Close()
	client, err := NewClient(server.URL, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	client.SetCampusID(7)
	if _, err := client.AdminRows(context.Background(), "token", "configs", 3); err != nil {
		t.Fatal(err)
	}
	if gotHeader != "7" {
		t.Fatalf("X-Campus-ID = %q, want 7", gotHeader)
	}
	client.SetCampusID(0)
	if _, err := client.AdminRows(context.Background(), "token", "configs", 3); err != nil {
		t.Fatal(err)
	}
	if gotHeader != "" {
		t.Fatalf("清零后不应传 X-Campus-ID, got %q", gotHeader)
	}
}

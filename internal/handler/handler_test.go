package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"

	cfg "short_url/internal/config"
	"short_url/internal/models"
	"short_url/internal/repository"
	"short_url/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	testApp    *fiber.App
	testConfig cfg.Config
)

func TestMain(m *testing.M) {
	config, err := cfg.NewConfig()
	if err != nil {
		panic(err)
	}
	testConfig = config

	dsn := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(config.PostgresUser, config.PostgresPassword),
		Host:     net.JoinHostPort(config.PostgresHost, config.PostgresPort),
		Path:     config.PostgresDB,
		RawQuery: "sslmode=disable",
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn.String())
	if err != nil {
		panic(err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		panic(err)
	}

	repo := repository.NewRepositoruURL(pool)
	if err := repo.EnsureSchema(ctx); err != nil {
		panic(err)
	}

	svc := service.NewURLService(repo)
	testApp = SetupApp(NewHandlerURL(svc), config.HTTPUser, config.HTTPPassword)

	os.Exit(m.Run())
}

func TestSave_Success(t *testing.T) {
	alias := uniqueAlias("saveok")
	body := `{"input_url":"https://example.com/success","alias":"` + alias + `"}`

	resp := doRequest(t, http.MethodPost, "/urls", body, true)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", resp.StatusCode, readBody(t, resp))
	}
}

func TestSave_BadRequest(t *testing.T) {
	resp := doRequest(t, http.MethodPost, "/urls", `{"input_url":`, true)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", resp.StatusCode, readBody(t, resp))
	}
}

func TestSave_Conflict(t *testing.T) {
	alias := uniqueAlias("conflict")
	body := `{"input_url":"https://example.com/conflict","alias":"` + alias + `"}`

	first := doRequest(t, http.MethodPost, "/urls", body, true)
	defer first.Body.Close()
	if first.StatusCode != http.StatusCreated {
		t.Fatalf("setup create failed: %d %s", first.StatusCode, readBody(t, first))
	}

	second := doRequest(t, http.MethodPost, "/urls", body, true)
	defer second.Body.Close()
	if second.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409, got %d: %s", second.StatusCode, readBody(t, second))
	}
}

func TestSave_Unauthorized(t *testing.T) {
	resp := doRequest(t, http.MethodPost, "/urls", `{"input_url":"https://example.com"}`, false)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d: %s", resp.StatusCode, readBody(t, resp))
	}
}

func TestUpdate_Success(t *testing.T) {
	created := createURL(t, uniqueAlias("upd"))

	body := `{"input_url":"https://example.com/updated"}`
	resp := doRequest(t, http.MethodPut, "/urls/"+created.ID.String(), body, true)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", resp.StatusCode, readBody(t, resp))
	}
}

func TestDelete_Success(t *testing.T) {
	created := createURL(t, uniqueAlias("del"))

	resp := doRequest(t, http.MethodDelete, "/urls/"+created.ID.String(), "", true)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204, got %d: %s", resp.StatusCode, readBody(t, resp))
	}
}

func TestRedirect_NotFound(t *testing.T) {
	resp := doRequest(t, http.MethodGet, "/missing-alias-xyz", "", false)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", resp.StatusCode, readBody(t, resp))
	}
}

func createURL(t *testing.T, alias string) models.CreateResDTO {
	t.Helper()

	body := `{"input_url":"https://example.com/` + alias + `","alias":"` + alias + `"}`
	resp := doRequest(t, http.MethodPost, "/urls", body, true)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create failed: %d %s", resp.StatusCode, readBody(t, resp))
	}

	var created models.CreateResDTO
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	return created
}

func doRequest(t *testing.T, method, path, body string, withAuth bool) *http.Response {
	t.Helper()

	var reader io.Reader
	if body != "" {
		reader = bytes.NewBufferString(body)
	}

	req := httptest.NewRequest(method, path, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if withAuth {
		req.SetBasicAuth(testConfig.HTTPUser, testConfig.HTTPPassword)
	}

	resp, err := testApp.Test(req, -1)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	return resp
}

func uniqueAlias(prefix string) string {
	return prefix + time.Now().Format("150405.000")
}

func readBody(t *testing.T, resp *http.Response) string {
	t.Helper()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return string(data)
}

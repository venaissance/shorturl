// Package handler 的 HTTP 集成测试
package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/user/shorturl/internal/cache"
	"github.com/user/shorturl/internal/model"
	"github.com/user/shorturl/internal/repository"
	"github.com/user/shorturl/internal/service"
	"github.com/user/shorturl/internal/util"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var testRouter *gin.Engine
var testRedis *redis.Client
var testDB *gorm.DB

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)

	dsn := "root:root123@tcp(localhost:3306)/shorturl_test?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		log.Fatalf("Failed to connect test database: %v", err)
	}
	testDB = db
	db.AutoMigrate(&model.ShortURL{})

	testRedis = redis.NewClient(&redis.Options{Addr: "localhost:6379", DB: 15})
	testCache := cache.NewShortURLCache(testRedis, 10*time.Minute)
	sf, _ := util.NewSnowflake(1)

	repo := repository.NewShortURLRepository(db)
	svc := service.NewShortURLService(repo, testCache, sf)
	h := NewShortURLHandler(svc)

	testRouter = gin.New()
	testRouter.GET("/health", h.HealthCheck)
	api := testRouter.Group("/api/v1")
	{
		api.POST("/shorten", h.Shorten)
	}
	testRouter.GET("/:code", h.Redirect)

	code := m.Run()
	db.Exec("DROP TABLE IF EXISTS short_urls")
	testRedis.FlushDB(context.Background())
	testRedis.Close()
	os.Exit(code)
}

func resetAll(t *testing.T) {
	t.Helper()
	testDB.Exec("TRUNCATE TABLE short_urls")
	testRedis.FlushDB(context.Background())
}

func doRequest(method, path, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	testRouter.ServeHTTP(w, req)
	return w
}

func TestHealthCheck(t *testing.T) {
	w := doRequest("GET", "/health", "")
	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
}

func TestShorten_Success(t *testing.T) {
	resetAll(t)
	w := doRequest("POST", "/api/v1/shorten", `{"url": "https://example.com/test"}`)
	if w.Code != http.StatusCreated {
		t.Errorf("status = %d, want 201, body = %s", w.Code, w.Body.String())
	}
	var resp ShortenResponse
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.ShortCode == "" {
		t.Error("expected non-empty short_code")
	}
}

func TestShorten_MissingURL(t *testing.T) {
	w := doRequest("POST", "/api/v1/shorten", `{}`)
	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", w.Code)
	}
}

func TestShorten_InvalidURL(t *testing.T) {
	w := doRequest("POST", "/api/v1/shorten", `{"url": "not-a-url"}`)
	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", w.Code)
	}
}

func TestShorten_EmptyBody(t *testing.T) {
	w := doRequest("POST", "/api/v1/shorten", "")
	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", w.Code)
	}
}

func TestShorten_InvalidJSON(t *testing.T) {
	w := doRequest("POST", "/api/v1/shorten", `{invalid}`)
	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", w.Code)
	}
}

func TestRedirect_Success(t *testing.T) {
	resetAll(t)
	w := doRequest("POST", "/api/v1/shorten", `{"url": "https://example.com/redirect"}`)
	var resp ShortenResponse
	json.Unmarshal(w.Body.Bytes(), &resp)

	w = doRequest("GET", "/"+resp.ShortCode, "")
	if w.Code != http.StatusFound {
		t.Errorf("status = %d, want 302", w.Code)
	}
	if loc := w.Header().Get("Location"); loc != "https://example.com/redirect" {
		t.Errorf("Location = %s, want https://example.com/redirect", loc)
	}
}

func TestRedirect_NotFound(t *testing.T) {
	resetAll(t)
	w := doRequest("GET", "/nonexist", "")
	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", w.Code)
	}
}

func TestEndToEnd_CreateAndRedirect(t *testing.T) {
	resetAll(t)
	target := "https://github.com/gin-gonic/gin"

	w := doRequest("POST", "/api/v1/shorten", `{"url": "`+target+`"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("create failed: %d %s", w.Code, w.Body.String())
	}
	var resp ShortenResponse
	json.Unmarshal(w.Body.Bytes(), &resp)

	w = doRequest("GET", "/"+resp.ShortCode, "")
	if w.Code != http.StatusFound {
		t.Fatalf("redirect failed: %d", w.Code)
	}
	if loc := w.Header().Get("Location"); loc != target {
		t.Errorf("Location = %s, want %s", loc, target)
	}

	// Idempotency
	w = doRequest("POST", "/api/v1/shorten", `{"url": "`+target+`"}`)
	var resp2 ShortenResponse
	json.Unmarshal(w.Body.Bytes(), &resp2)
	if resp2.ShortCode != resp.ShortCode {
		t.Errorf("idempotency broken: %s vs %s", resp.ShortCode, resp2.ShortCode)
	}
}

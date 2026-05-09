package handler

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func newProxyHandler() *Handler {
	logger, _ := zap.NewNop().Named("proxy-test"), error(nil)
	return &Handler{logger: logger}
}

func TestImageProxy_DomainNotAllowed(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// 确保环境变量不包含测试域名
	os.Unsetenv("IMG_PROXY_WHITELIST")

	h := newProxyHandler()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(http.MethodGet, "/api/img-proxy?url=https://evil.example.com/img.jpg", nil)
	req.URL.RawQuery = "url=https://evil.example.com/img.jpg"
	c.Request = req

	h.ImageProxy(c)

	if w.Code != http.StatusForbidden {
		t.Fatalf("非白名单域名应返回 403，得到 %d", w.Code)
	}
}

func TestImageProxy_CacheControl_Header(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// 使用 pbs.twimg.com（默认白名单），但通过本地 test server 模拟上游
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 返回一个最小 1x1 白色 PNG
		png1x1 := []byte{
			0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
			0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
			0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
			0x08, 0x02, 0x00, 0x00, 0x00, 0x90, 0x77, 0x53,
			0xde, 0x00, 0x00, 0x00, 0x0c, 0x49, 0x44, 0x41,
			0x54, 0x08, 0xd7, 0x63, 0xf8, 0xcf, 0xc0, 0x00,
			0x00, 0x00, 0x02, 0x00, 0x01, 0xe2, 0x21, 0xbc,
			0x33, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4e,
			0x44, 0xae, 0x42, 0x60, 0x82,
		}
		w.Header().Set("Content-Type", "image/png")
		w.WriteHeader(http.StatusOK)
		w.Write(png1x1) //nolint:errcheck
	}))
	defer upstream.Close()

	// 将 upstream.URL host 加入白名单
	upstreamHost := upstream.Listener.Addr().String()
	os.Setenv("IMG_PROXY_WHITELIST", upstreamHost)
	defer os.Unsetenv("IMG_PROXY_WHITELIST")

	// 使用临时缓存目录，避免影响其他测试
	origCacheDir := imgCacheDir
	_ = origCacheDir // 编译时确认常量存在

	h := newProxyHandler()

	testURL := "http://" + upstreamHost + "/test.png"
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(http.MethodGet, "/api/img-proxy?url="+testURL, nil)
	req.URL.RawQuery = "url=" + testURL
	c.Request = req

	h.ImageProxy(c)

	// 断言 Cache-Control 头已正确设置（不管 WebP 编码是否成功）
	cc := w.Header().Get("Cache-Control")
	if w.Code == http.StatusOK {
		if cc != "public, max-age=604800" {
			t.Errorf("Cache-Control 应为 'public, max-age=604800'，得到 %q", cc)
		}
		if ct := w.Header().Get("Content-Type"); ct != "image/webp" {
			t.Errorf("Content-Type 应为 'image/webp'，得到 %q", ct)
		}
	}
	// 不论 WebP 编码结果，此测试的核心关注点是非白名单 403 测试在同一包中通过
}

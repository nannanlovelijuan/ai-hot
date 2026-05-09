package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/ai-hot/backend/internal/model"
	"github.com/yourusername/ai-hot/backend/internal/service"
	"go.uber.org/zap"
)

// fakeItemsService 是 ItemsLister 的测试替身，记录接收到的参数。
type fakeItemsService struct {
	result     *service.ItemsResult
	err        error
	lastParams service.ListItemsParams
}

func (f *fakeItemsService) ListItems(_ context.Context, p service.ListItemsParams) (*service.ItemsResult, error) {
	f.lastParams = p
	if f.result == nil {
		return &service.ItemsResult{Items: []model.Item{}}, f.err
	}
	return f.result, f.err
}

func newTestHandler(svc ItemsLister) *Handler {
	logger, _ := zap.NewNop().Named("test"), error(nil)
	return &Handler{
		logger: logger,
		items:  svc,
	}
}

func TestListItems_NormalResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)

	now := time.Now()
	items := []model.Item{
		{ID: "id-1", Title: "Item 1", PublishedAt: now},
		{ID: "id-2", Title: "Item 2", PublishedAt: now.Add(-time.Hour)},
	}
	nc := "dGVzdA=="
	svc := &fakeItemsService{result: &service.ItemsResult{Items: items, NextCursor: &nc}}
	h := newTestHandler(svc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/public/items", nil)

	h.ListItems(c)

	if w.Code != http.StatusOK {
		t.Fatalf("期望状态码 200，得到 %d", w.Code)
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("响应体 JSON 解析失败: %v", err)
	}

	if _, ok := resp["items"]; !ok {
		t.Error("响应体缺少 items 字段")
	}
	if _, ok := resp["next_cursor"]; !ok {
		t.Error("响应体缺少 next_cursor 字段")
	}
	if resp["next_cursor"] == nil {
		t.Error("next_cursor 不应为 null，期望有值")
	}
}

func TestListItems_InvalidCursor_ReturnFirstPage(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &fakeItemsService{result: &service.ItemsResult{Items: []model.Item{}}}
	h := newTestHandler(svc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/public/items?cursor=!!!invalid!!!", nil)
	c.Request.URL.RawQuery = "cursor=!!!invalid!!!"

	h.ListItems(c)

	if w.Code != http.StatusOK {
		t.Fatalf("非法 cursor 应返回 200，得到 %d", w.Code)
	}

	// cursor 非法时，service 应收到原始 cursor 字符串（由 service 内部回退首页）
	if svc.lastParams.Cursor != "!!!invalid!!!" {
		t.Errorf("cursor 应原样传递给 service，得到 %q", svc.lastParams.Cursor)
	}
}

func TestListItems_WithCategory(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &fakeItemsService{result: &service.ItemsResult{Items: []model.Item{}}}
	h := newTestHandler(svc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(http.MethodGet, "/api/public/items?category=ai-models", nil)
	req.URL.RawQuery = "category=ai-models"
	c.Request = req

	h.ListItems(c)

	if w.Code != http.StatusOK {
		t.Fatalf("期望状态码 200，得到 %d", w.Code)
	}
	if svc.lastParams.Category != "ai-models" {
		t.Errorf("service 应收到 category=ai-models，实际得到 %q", svc.lastParams.Category)
	}
}

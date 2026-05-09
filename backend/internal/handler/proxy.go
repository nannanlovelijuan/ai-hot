package handler

import (
	"context"
	"crypto/md5"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/chai2010/webp"
	"github.com/gin-gonic/gin"
)

const (
	imgCacheDir     = "./cache/img"
	imgCacheDays    = 7 * 24 * time.Hour
	imgDownloadTimeout = 10 * time.Second
)

// defaultWhitelist 是默认允许代理的域名列表。
var defaultWhitelist = []string{"pbs.twimg.com", "abs.twimg.com", "huggingface.co", "blogger.googleusercontent.com"}

// ImageProxy 代理并缓存白名单域名的图片，转换为 WebP 格式返回。
func (h *Handler) ImageProxy(c *gin.Context) {
	rawURL := c.Query("url")
	if rawURL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing url parameter"})
		return
	}

	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Host == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid url"})
		return
	}

	if !isDomainAllowed(parsed.Host) {
		c.JSON(http.StatusForbidden, gin.H{"error": "domain not allowed"})
		return
	}

	// 以 md5 作为缓存文件名，避免路径遍历
	cacheFile := filepath.Join(imgCacheDir, fmt.Sprintf("%x.webp", md5.Sum([]byte(rawURL))))

	// 检查本地缓存（stat mtime）
	if info, err := os.Stat(cacheFile); err == nil {
		if time.Since(info.ModTime()) < imgCacheDays {
			c.Header("Cache-Control", "public, max-age=604800")
			c.Header("Content-Type", "image/webp")
			c.File(cacheFile)
			return
		}
	}

	// 下载原图
	imgData, err := downloadImage(c.Request.Context(), rawURL)
	if err != nil {
		h.logger.Error("下载图片失败", errorField(err))
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to fetch image"})
		return
	}

	// 编码为 WebP
	if err := os.MkdirAll(imgCacheDir, 0o755); err != nil {
		h.logger.Error("创建缓存目录失败", errorField(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "cache error"})
		return
	}

	if err := encodeWebP(imgData, cacheFile); err != nil {
		h.logger.Error("WebP 编码失败", errorField(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "encode error"})
		return
	}

	c.Header("Cache-Control", "public, max-age=604800")
	c.Header("Content-Type", "image/webp")
	c.File(cacheFile)
}

// isDomainAllowed 检查 host（含可能的端口）是否在白名单内。
func isDomainAllowed(host string) bool {
	// 去掉端口部分
	domain := host
	if idx := strings.LastIndex(host, ":"); idx != -1 {
		domain = host[:idx]
	}

	whitelist := buildWhitelist()
	for _, allowed := range whitelist {
		if domain == allowed {
			return true
		}
	}
	return false
}

// buildWhitelist 从环境变量 IMG_PROXY_WHITELIST 读取白名单，合并默认值。
func buildWhitelist() []string {
	env := os.Getenv("IMG_PROXY_WHITELIST")
	list := make([]string, 0, len(defaultWhitelist))
	list = append(list, defaultWhitelist...)
	if env != "" {
		for _, d := range strings.Split(env, ",") {
			d = strings.TrimSpace(d)
			if d != "" {
				list = append(list, d)
			}
		}
	}
	return list
}

// downloadImage 下载图片，使用 10 秒超时。
func downloadImage(ctx context.Context, rawURL string) (image.Image, error) {
	ctx, cancel := context.WithTimeout(ctx, imgDownloadTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("构造请求: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("下载图片: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("上游返回 %d", resp.StatusCode)
	}

	img, _, err := image.Decode(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("解码图片: %w", err)
	}
	return img, nil
}

// encodeWebP 将图片以 quality=80 编码为 WebP 并写入文件。
func encodeWebP(img image.Image, path string) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("创建缓存文件: %w", err)
	}
	defer f.Close()

	if err := webp.Encode(f, img, &webp.Options{Lossless: false, Quality: 80}); err != nil {
		// 编码失败时删除不完整文件
		_ = os.Remove(path)
		return fmt.Errorf("WebP 编码: %w", err)
	}
	return nil
}


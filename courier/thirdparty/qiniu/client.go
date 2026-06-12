package qiniu

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
)

type Client struct {
	accessKey  string
	secretKey  string
	bucket     string
	domain     string
	uploadHost string
	httpCli    *http.Client
}

func NewClient(accessKey, secretKey, bucket, domain string) *Client {
	domain = strings.TrimRight(domain, "/")
	return &Client{
		accessKey:  accessKey,
		secretKey:  secretKey,
		bucket:     bucket,
		domain:     domain,
		uploadHost: "https://upload.qiniup.com",
		httpCli:    &http.Client{Timeout: 30 * time.Second},
	}
}

func NewClientWithHost(accessKey, secretKey, bucket, domain, uploadHost string) *Client {
	c := NewClient(accessKey, secretKey, bucket, domain)
	if uploadHost != "" {
		c.uploadHost = uploadHost
	}
	return c
}

const maxUploadSize = 10 << 20 // 10MB

// Upload 上传文件数据到七牛云，返回可访问的 URL
// key 为文件路径，如 "feedback/2026/06/10/abc.jpg"
func (c *Client) Upload(data []byte, key string) (string, error) {
	if len(data) > maxUploadSize {
		return "", fmt.Errorf("文件大小超过限制: %d > %d", len(data), maxUploadSize)
	}
	token := c.makeUploadToken(key)
	log.Printf("[qiniu] upload key=%s, dataLen=%d", key, len(data))

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	writer.WriteField("token", token)
	writer.WriteField("key", key)

	part, err := writer.CreateFormFile("file", path.Base(key))
	if err != nil {
		return "", fmt.Errorf("qiniu create form file: %w", err)
	}
	if _, err := part.Write(data); err != nil {
		return "", fmt.Errorf("qiniu write file: %w", err)
	}
	writer.Close()

	req, err := http.NewRequest("POST", c.uploadHost, body)
	if err != nil {
		return "", fmt.Errorf("qiniu new request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.httpCli.Do(req)
	if err != nil {
		return "", fmt.Errorf("qiniu upload request: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	log.Printf("[qiniu] response status=%d", resp.StatusCode)

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("qiniu upload failed: status=%d", resp.StatusCode)
	}

	var result struct {
		Key string `json:"key"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", fmt.Errorf("qiniu decode response: %w, body=%s", err, string(respBody))
	}

	return c.domain + "/" + result.Key, nil
}

// makeUploadToken 生成七牛上传凭证
func (c *Client) makeUploadToken(key string) string {
	putPolicy := map[string]interface{}{
		"scope":      c.bucket + ":" + key,
		"deadline":   time.Now().Add(time.Hour).Unix(),
		"returnBody": `{"key":"$(key)"}`,
	}
	policyJSON, _ := json.Marshal(putPolicy)
	encodedPolicy := base64.URLEncoding.EncodeToString(policyJSON)

	h := hmac.New(sha1.New, []byte(c.secretKey))
	h.Write([]byte(encodedPolicy))
	sign := base64.URLEncoding.EncodeToString(h.Sum(nil))

	return c.accessKey + ":" + sign + ":" + encodedPolicy
}

// GenerateKey 生成唯一的文件路径
func GenerateKey(prefix, ext string) string {
	now := time.Now()
	return fmt.Sprintf("%s/%04d/%02d/%02d/%d%s",
		prefix, now.Year(), now.Month(), now.Day(),
		now.UnixNano(), ext)
}

// ParseExt 从 Content-Type 或文件名获取扩展名
func ParseExt(filename string) string {
	ext := path.Ext(filename)
	if ext == "" {
		return ".jpg"
	}
	return ext
}

// EscapeKey URL encode key to avoid special characters
func EscapeKey(key string) string {
	return url.PathEscape(key)
}

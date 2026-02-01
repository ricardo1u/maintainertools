package main

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// 最大并发探测数（可根据服务器能力调整）
const MAX_CONCURRENT_PROBES = 10

// 信号量：缓冲 channel，容量 = 最大并发数
var probeSemaphore = make(chan struct{}, MAX_CONCURRENT_PROBES)

// ProbeRequest 是前端发来的请求体
type ProbeRequest struct {
	URL string `json:"url"`
}

// 存活性服务器逆序列化
type HealthResponse struct {
	Status string `json:"status"`
}

// ProbeResult 是返回给前端的结果
type ProbeResult struct {
	Status    string `json:"status"`   // "success" or "failed"
	Duration  int64  `json:"duration"` // 毫秒
	Error     string `json:"error,omitempty"`
	Timestamp string `json:"timestamp"`
	Tlstime   string `json:"tlstime,omitempty"` //证书有效时间，只有https会有这个字段
}

// probeURL 执行实际的 HTTP 探测
func probeURL(rawURL string) ProbeResult {
	start := time.Now()
	timestamp := time.Now().Format("15:04:05")

	// 1. 标准化 URL（确保有 http/https 前缀）
	targetURL := ensureHTTPPrefix(rawURL)
	isHTTPS := strings.HasPrefix(targetURL, "https://")

	var certExpiry string
	var certError error

	// 2. 如果是 HTTPS，尝试获取证书信息（不影响主流程）
	if isHTTPS {
		certExpiry, certError = getCertExpiryFromURL(targetURL)
	}

	// 3. 执行 HTTP 探活（所有 URL 都要）
	finalURL := targetURL + "/health"
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true, // ← 关键！跳过证书验证
		},
	}
	client := &http.Client{
		Timeout:   10 * time.Second,
		Transport: tr, // ← 使用自定义 transport
	}
	resp, httpErr := client.Get(finalURL)

	// 4. 构造结果
	result := ProbeResult{
		Timestamp: timestamp,
	}

	// 处理 HTTP 探活结果
	if httpErr != nil {
		result.Status = "failed"
		result.Error = "HTTP 探活失败: " + httpErr.Error()
	} else {
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)

		// 尝试解析健康状态
		var health HealthResponse
		jsonErr := json.Unmarshal(body, &health)

		if jsonErr == nil && health.Status == "alive" {
			result.Status = "success"
		} else {
			result.Status = "failed"
			if jsonErr != nil {
				result.Error = "响应非 JSON 或解析失败"
			} else {
				result.Error = fmt.Sprintf("健康检查失败: status=%s", health.Status)
			}
		}
	}

	// 5. 填充证书信息（无论 HTTP 成败）
	if isHTTPS {
		if certError != nil {
			// 合并错误：如果 HTTP 已失败，追加证书错误；否则主错误是证书
			if result.Error != "" {
				result.Error += "; 证书检查也失败: " + certError.Error()
			} else {
				result.Status = "failed"
				result.Error = "证书检查失败: " + certError.Error()
			}
		} else {
			result.Tlstime = certExpiry // 如 "还有 28 天过期"
		}
	}

	// 6. 最后计算耗时
	result.Duration = time.Since(start).Milliseconds()

	return result
}

// 辅助函数：确保 URL 有 http/https 前缀
func ensureHTTPPrefix(url string) string {
	url = strings.TrimSpace(url)
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return "http://" + url
	}
	return url
}

// healthHandler 用于存活性探针
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "alive",
	})
}

// probeHandler 处理前端探测请求
func probeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusOK)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ProbeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.URL == "" {
		http.Error(w, "URL is required", http.StatusBadRequest)
		return
	}

	// 🔒 尝试获取一个并发槽位（带超时，避免永久阻塞）
	select {
	case probeSemaphore <- struct{}{}:
		// 成功获取
		defer func() { <-probeSemaphore }() // 释放槽位
	case <-time.After(5 * time.Second):
		// 等待超过 5 秒，拒绝请求
		http.Error(w, "系统繁忙，请稍后再试", http.StatusServiceUnavailable)
		log.Println("Probe request rejected due to concurrency limit")
		return
	}

	result := probeURL(req.URL)

	// 设置 CORS
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func main() {
	// ===== 1. 健康检查服务器 (:8081) =====
	healthMux := http.NewServeMux()
	healthMux.HandleFunc("/health", healthHandler)

	go func() {
		log.Println("Health server listening on :8081")
		if err := http.ListenAndServe(":8081", healthMux); err != nil {
			log.Fatalf("Health server failed: %v", err)
		}
	}()

	// ===== 2. 探针服务器 (:8080) =====
	probeMux := http.NewServeMux()
	probeMux.HandleFunc("/probe", probeHandler)

	go func() {
		log.Println("Probe server listening on :8080")
		if err := http.ListenAndServe(":8080", probeMux); err != nil {
			log.Fatalf("Probe server failed: %v", err)
		}
	}()

	// ===== 3. HTTPS 服务器 (:8082) =====
	httpsMux := http.NewServeMux()
	httpsMux.HandleFunc("/health", httpshandler) // 这个 /health 可返回证书信息

	go func() {
		log.Println("HTTPS server listening on :8082")
		if err := http.ListenAndServeTLS(":8082", "server.crt", "server.key", httpsMux); err != nil {
			log.Fatalf("HTTPS server failed: %v", err)
		}
	}()

	// 主 goroutine 阻塞等待
	select {}
}

func getCertExpiryFromURL(targetURL string) (string, error) {
	u, err := url.Parse(targetURL)
	if err != nil {
		return "", fmt.Errorf("invalid URL: %w", err)
	}
	if u.Scheme != "https" {
		return "", fmt.Errorf("only HTTPS URLs supported")
	}

	host := u.Host
	if !strings.Contains(host, ":") {
		host += ":443"
	}

	// ⚠️ 关键：设置 InsecureSkipVerify: true
	// 这样即使自签名/域名不匹配，也能完成 TLS 握手并获取证书
	conn, err := tls.Dial("tcp", host, &tls.Config{
		ServerName:         u.Hostname(),
		InsecureSkipVerify: true, // ← 允许 bad certificate
	})
	if err != nil {
		return "", fmt.Errorf("TLS dial failed: %w", err)
	}
	defer conn.Close()

	certs := conn.ConnectionState().PeerCertificates
	if len(certs) == 0 {
		return "", fmt.Errorf("no certificate received")
	}

	validTo := certs[0].NotAfter
	now := time.Now()

	if now.After(validTo) {
		return "证书已过期！", nil
	}

	daysLeft := int(validTo.Sub(now).Hours() / 24)
	if daysLeft < 0 {
		daysLeft = 0
	}
	return fmt.Sprintf("还有 %d 天过期", daysLeft), nil
}

func httpshandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "alive",
	})
}

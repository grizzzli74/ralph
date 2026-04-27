package agentkit

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const maxRulesDownload = 512 << 10

// FetchRulesFromURL скачивает текст по HTTPS и сохраняет в .cursor/rules/fetched-remote-rules.mdc.
func FetchRulesFromURL(repoRoot, raw string) (savedPath string, err error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return "", fmt.Errorf("разрешён только https-URL с хостом")
	}
	client := &http.Client{Timeout: 25 * time.Second}
	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "ralph/1.0 (+agent-prompt-kit)")
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("загрузка: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return "", fmt.Errorf("HTTP %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxRulesDownload+1))
	if err != nil {
		return "", err
	}
	if len(body) > maxRulesDownload {
		return "", fmt.Errorf("ответ слишком большой (>%d байт)", maxRulesDownload)
	}
	rulesDir := filepath.Join(repoRoot, ".cursor", "rules")
	if err := os.MkdirAll(rulesDir, 0o755); err != nil {
		return "", err
	}
	out := filepath.Join(rulesDir, "fetched-remote-rules.mdc")
	header := "---\ndescription: Загружено ralph по URL (проверьте и отредактируйте)\nalwaysApply: false\n---\n\n"
	content := header + string(body)
	if err := os.WriteFile(out, []byte(content), 0o644); err != nil {
		return "", err
	}
	return out, nil
}

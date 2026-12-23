package github

import (
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
)

const imageMaxBytes = 32 << 20

var (
	ghAuthOnce  sync.Once
	ghAuthToken string
	imageClient = &http.Client{Timeout: 60 * time.Second}
)

// LoadIssueImage fetches remote pictures for issue bodies shown as Markdown.
func LoadIssueImage(url string) (ui.ImageSource, error) {
	u := strings.TrimSpace(url)
	if u == "" || (!strings.HasPrefix(u, "https://") && !strings.HasPrefix(u, "http://")) {
		return nil, fmt.Errorf("unsupported image url")
	}
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	if token := githubAuthToken(); token != "" && strings.Contains(strings.ToLower(u), "github.com") {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("Accept", "image/*,*/*;q=0.8")
	res, err := imageClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return nil, fmt.Errorf("image GET %s: %s", u, res.Status)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, imageMaxBytes))
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("empty image")
	}
	if strings.HasSuffix(strings.ToLower(u), ".svg") {
		return ui.ParseSVG(data)
	}
	return ui.DecodeBitmapScaled(data, 2048)
}

func githubAuthToken() string {
	ghAuthOnce.Do(func() {
		out, err := exec.Command("gh", "auth", "token").Output()
		if err != nil {
			return
		}
		ghAuthToken = strings.TrimSpace(string(out))
	})
	return ghAuthToken
}

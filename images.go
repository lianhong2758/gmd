package gmd

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "golang.org/x/image/webp"
)

const imageLimit = 16 << 20

func decodeImage(r io.Reader) (image.Image, error) {
	data, err := io.ReadAll(io.LimitReader(r, imageLimit+1))
	if err != nil {
		return nil, err
	}
	if len(data) > imageLimit {
		return nil, fmt.Errorf("image exceeds 16 MiB")
	}
	if raw := bytes.TrimSpace(bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})); len(raw) > 0 && raw[0] == '<' {
		return decodeSVG(raw)
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 24_000_000/cfg.Height {
		return nil, fmt.Errorf("invalid or oversized image dimensions")
	}
	im, _, err := image.Decode(bytes.NewReader(data))
	return im, err
}

func localImage(base, src string) (image.Image, error) {
	if strings.HasPrefix(src, "data:image/") {
		head, data, ok := strings.Cut(src, ",")
		if ok && strings.SplitN(head, ";", 2)[0] == "data:image/svg+xml" && !strings.HasSuffix(head, ";base64") {
			if len(data) > imageLimit*3 {
				return nil, fmt.Errorf("oversized SVG URL")
			}
			raw, err := url.PathUnescape(data)
			if err != nil {
				return nil, err
			}
			return decodeImage(strings.NewReader(raw))
		}
		if !ok || !strings.HasSuffix(head, ";base64") {
			return nil, fmt.Errorf("expected base64 image")
		}
		return decodeImage(base64.NewDecoder(base64.StdEncoding, strings.NewReader(data)))
	}
	if strings.Contains(src, "://") {
		return nil, fmt.Errorf("network images disabled")
	}
	path, err := url.PathUnescape(src)
	if err != nil {
		return nil, err
	}
	path = filepath.FromSlash(path)
	if !filepath.IsAbs(path) {
		path = filepath.Join(base, path)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return decodeImage(f)
}

// LoadImage loads local files, Base64 data or HTTP(S) images. Use only for trusted documents.
//
// 加载本地文件、Base64 数据或 HTTP(S) 图片，仅用于可信文档。
func LoadImage(base, src string) (image.Image, error) {
	if !strings.HasPrefix(src, "https://") && !strings.HasPrefix(src, "http://") {
		return localImage(base, src)
	}
	client := http.Client{Timeout: 12 * time.Second}
	resp, err := client.Get(src)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("image: %s", resp.Status)
	}
	return decodeImage(resp.Body)
}

func (l *layout) picture(src string, width float64, requested imageSize) (box, bool) {
	// Cache failures too, so a table width probe and the final layout agree.
	// 失败结果也要缓存，确保表格列宽估算与最终排版使用相同的加载结果。
	im, ok := l.images[src]
	if !ok {
		var err error
		im, err = l.options.ImageLoader(l.options.BaseDir, src)
		if err != nil || im == nil || im.Bounds().Empty() {
			if err == nil {
				err = fmt.Errorf("empty image")
			}
			l.issue(fmt.Errorf("image %.100s: %w", src, err))
			im = nil
		}
		l.images[src] = im
	}
	if im == nil {
		return box{}, false
	}
	size := im.Bounds().Size()
	w, h := requested.fit(float64(size.X), float64(size.Y), width)
	return box{w: w, h: h, base: h, drawing: drawing{ops: []operation{{w: w, h: h, img: im}}}}, true
}

package server

import "testing"

// embed 内置的 UI 资源要按扩展名给出正确的 Content-Type：SVG 以
// application/octet-stream 返回时浏览器拒绝把它当图片渲染，侧栏/标签页里
// 超过 Vite 内联阈值（4KB）的图标（如 go.svg）就会整片空白。
func TestMimeTypeByExtUIImages(t *testing.T) {
	cases := map[string]string{
		"assets/go-mxExEbnD.svg": "image/svg+xml",
		"assets/logo.png":        "image/png",
		"assets/a.jpg":           "image/jpeg",
		"assets/favicon.ico":     "image/x-icon",
		"assets/index.css":       "text/css; charset=utf-8",
		"assets/index.js":        "application/javascript; charset=utf-8",
	}
	for path, want := range cases {
		if got := mimeTypeByExt(path); got != want {
			t.Errorf("mimeTypeByExt(%q) = %q, want %q", path, got, want)
		}
	}
}

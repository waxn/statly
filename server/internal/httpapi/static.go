package httpapi

import (
	"io/fs"
	"net/http"
	"strings"

	webassets "github.com/linusthoreson/statly/web"
)

// staticHandler serves the embedded SvelteKit dashboard with SPA fallback: any
// path that isn't a real asset returns index.html so client-side routing works.
// When the dashboard wasn't embedded (dev builds), it serves a short notice.
func staticHandler() http.Handler {
	assets, ok := webassets.Assets()
	if !ok {
		return http.HandlerFunc(devNotice)
	}
	fileServer := http.FileServer(http.FS(assets))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Serve the file if it exists; otherwise fall back to index.html.
		p := strings.TrimPrefix(r.URL.Path, "/")
		if p == "" {
			p = "index.html"
		}
		if _, err := fs.Stat(assets, p); err != nil {
			r = r.Clone(r.Context())
			r.URL.Path = "/"
		}
		fileServer.ServeHTTP(w, r)
	})
}

func devNotice(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`<!doctype html><html><head><meta charset="utf-8">
<title>Statly</title><style>body{font:16px/1.6 system-ui;max-width:40rem;margin:4rem auto;padding:0 1rem;color:#222}code{background:#eee;padding:.1rem .3rem;border-radius:4px}</style></head>
<body><h1>📊 Statly server</h1>
<p>The API is running, but the dashboard wasn't embedded in this build.</p>
<p>For development, run the web app separately:</p>
<pre><code>cd web &amp;&amp; npm install &amp;&amp; npm run dev</code></pre>
<p>For production, build with the dashboard embedded (the Docker image does this):</p>
<pre><code>cd web &amp;&amp; npm run build
go build -tags embedweb ./server/cmd/statly</code></pre>
</body></html>`))
}

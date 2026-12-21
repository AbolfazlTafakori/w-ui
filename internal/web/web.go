// Package web serves the compiled frontend from inside the binary.
//
// Embedding it is what keeps deployment to a single file: there is no asset
// directory to copy alongside the binary and no way for the UI and the API to
// drift out of step, because they ship as one artifact.
package web

import (
	"bytes"
	"compress/gzip"
	"embed"
	"html"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
)

//go:embed all:dist
var dist embed.FS

// compressed is one asset precompressed once at startup: its content type and
// its gzip-encoded bytes. The panel's script and style are tens to hundreds of
// kilobytes of text, and on the throttled links the panel is often reached
// over, sending them raw is the difference between the page coming up and the
// page seeming not to. Compressed once here, not per request, so a busy panel
// spends no CPU on it; the fonts and images are already compressed formats and
// are left as they are.
type compressed struct {
	ctype string
	gz    []byte
}

// gzipMinBytes is the size below which gzip's own framing costs more than it
// saves, so a tiny file is served as it is.
const gzipMinBytes = 512

// compressible reports whether an asset is worth gzipping by its extension.
// Only text does: JavaScript, CSS, the app shell, SVG, and the JSON/source-map
// odds and ends. woff2, png and the like are already compressed.
func compressible(name string) bool {
	switch strings.ToLower(path.Ext(name)) {
	case ".js", ".mjs", ".css", ".html", ".svg", ".json", ".map", ".txt", ".webmanifest", ".xml":
		return true
	}
	return false
}

// typeByName is the content type to send with a precompressed asset. We write
// those bytes ourselves rather than through http.FileServer, so the type it
// would have inferred from the extension has to be set by hand.
func typeByName(name string) string {
	if t := mime.TypeByExtension(path.Ext(name)); t != "" {
		return t
	}
	switch strings.ToLower(path.Ext(name)) {
	case ".js", ".mjs":
		return "text/javascript; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".map", ".json":
		return "application/json"
	case ".html":
		return "text/html; charset=utf-8"
	}
	return "application/octet-stream"
}

// gzipBytes compresses b at the best ratio. Startup cost only.
func gzipBytes(b []byte) []byte {
	var buf bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	_, _ = zw.Write(b)
	_ = zw.Close()
	return buf.Bytes()
}

// acceptsGzip reports whether the caller said it takes gzip.
func acceptsGzip(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Accept-Encoding"), "gzip")
}

// precompress gzips every compressible asset once, keyed by the same cleaned
// path the request handler looks a file up by.
func precompress(client fs.FS) map[string]*compressed {
	out := map[string]*compressed{}
	_ = fs.WalkDir(client, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || name == "index.html" || !compressible(name) {
			return nil
		}
		raw, err := fs.ReadFile(client, name)
		if err != nil || len(raw) < gzipMinBytes {
			return nil
		}
		gz := gzipBytes(raw)
		// A file that does not actually shrink (already dense) is left to the
		// plain file server rather than carrying a useless encoding.
		if len(gz) >= len(raw) {
			return nil
		}
		out[name] = &compressed{ctype: typeByName(name), gz: gz}
		return nil
	})
	return out
}

// Handler serves the built frontend, falling back to index.html so that client
// side routes survive a page reload.
//
// base is the URL prefix the panel is mounted at, "/" for none. It is written
// into the page's <base> tag once, here, rather than being baked into the
// build: the prefix is chosen at install time and the binary is the same one
// everywhere.
func Handler(base string) (http.Handler, error) {
	client, err := fs.Sub(dist, "dist")
	if err != nil {
		return nil, err
	}
	files := http.FS(client)
	server := http.FileServer(files)

	// Rewritten once at startup, not per request: it is the same bytes every
	// time, and index.html is the one file served on nearly every navigation.
	index, indexErr := readIndex(client, base)
	// The shell too is served compressed to a caller that takes it; it is the
	// first thing every visit downloads.
	var indexGz []byte
	if indexErr == nil && len(index) >= gzipMinBytes {
		indexGz = gzipBytes(index)
	}

	assets := precompress(client)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name == "" {
			name = "index.html"
		}

		if name == "index.html" {
			serveIndex(w, r, index, indexGz, indexErr)
			return
		}

		f, err := client.Open(name)
		if err != nil {
			// A missing build file is missing. Answered with the app shell,
			// a page file a tab from before an update asks for arrived as
			// HTML with a 200, and the browser tried to run it as a script;
			// a 404 is what lets the page see it and load the new build.
			if strings.HasPrefix(name, "assets/") {
				http.NotFound(w, r)
				return
			}
			// Not a real file: this is a client-side route, so hand back the
			// app shell and let the router work out what to render.
			serveIndex(w, r, index, indexGz, indexErr)
			return
		}
		f.Close()

		// Hashed asset filenames change whenever their content does, so they
		// can be cached indefinitely; index.html must not be.
		if strings.HasPrefix(name, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			// A top-level file that is not a hashed asset (a favicon, say) can
			// change from one build to the next under the same name, so it is
			// never cached either -- the same staleness the shell would have.
			w.Header().Set("Cache-Control", "no-store")
		}

		// The precompressed copy, when there is one and the caller takes it.
		// Everything else goes to the file server unchanged, so range
		// requests and conditional gets keep working as before.
		if a := assets[name]; a != nil && acceptsGzip(r) {
			h := w.Header()
			h.Set("Content-Type", a.ctype)
			h.Set("Content-Encoding", "gzip")
			h.Add("Vary", "Accept-Encoding")
			w.Write(a.gz)
			return
		}
		server.ServeHTTP(w, r)
	}), nil
}

func serveIndex(w http.ResponseWriter, r *http.Request, index, indexGz []byte, err error) {
	if err != nil {
		http.Error(w, "frontend not built: run npm run build in web/", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// no-store, not no-cache: the app shell points at the hashed asset files of
	// one build, and after an update it must point at the new ones. "no-cache"
	// only asks the browser to revalidate, and this shell carries no ETag or
	// Last-Modified to revalidate against, so a browser that cannot revalidate
	// (or chooses not to) keeps serving the old shell -- which keeps loading the
	// old, immutable-cached assets, and the panel is stuck on the previous
	// version until its cache is cleared by hand. "no-store" forbids caching the
	// shell at all, so every load fetches the current one; it is ~1 KB gzipped.
	w.Header().Set("Cache-Control", "no-store")
	if indexGz != nil && acceptsGzip(r) {
		h := w.Header()
		h.Set("Content-Encoding", "gzip")
		h.Add("Vary", "Accept-Encoding")
		w.WriteHeader(http.StatusOK)
		w.Write(indexGz)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write(index)
}

// readIndex loads the app shell and points its <base> at where the panel is
// actually mounted.
//
// The tag is expected: it is in the source index.html so that the dev server
// resolves the same way the binary does. If it is somehow missing, one is put
// in rather than serving a page whose every asset URL would be wrong.
func readIndex(client fs.FS, base string) ([]byte, error) {
	data, err := fs.ReadFile(client, "index.html")
	if err != nil {
		return nil, err
	}
	if base == "" {
		base = "/"
	}
	want := `<base href="` + html.EscapeString(base) + `" />`

	if i := bytes.Index(data, []byte("<base ")); i >= 0 {
		if j := bytes.IndexByte(data[i:], '>'); j >= 0 {
			return append(append(append([]byte{}, data[:i]...), want...), data[i+j+1:]...), nil
		}
	}
	if i := bytes.Index(data, []byte("<head>")); i >= 0 {
		at := i + len("<head>")
		return append(append(append([]byte{}, data[:at]...), "\n    "+want...), data[at:]...), nil
	}
	return data, nil
}

// MountAt puts the whole panel behind a URL prefix.
//
// Anything outside the prefix gets a plain 404 -- the same answer as a path
// that does not exist -- so a scanner sweeping the address learns nothing about
// whether a panel is here at all. That is the entire point of the prefix, and
// a helpful redirect or a distinctive error page would give it away.
func MountAt(base string, next http.Handler) http.Handler {
	if base == "" || base == "/" {
		return next
	}
	bare := strings.TrimSuffix(base, "/")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch p := r.URL.Path; {
		case p == bare:
			// Somebody typed the prefix without its trailing slash. They
			// already know the secret, so sending them one step on costs
			// nothing and saves a confusing 404.
			http.Redirect(w, r, base, http.StatusMovedPermanently)
		case strings.HasPrefix(p, base):
			inner := r.Clone(r.Context())
			// Keep the leading slash: the mux below is mounted at the root.
			inner.URL.Path = p[len(bare):]
			next.ServeHTTP(w, inner)
		default:
			http.NotFound(w, r)
		}
	})
}

// Built reports whether a real frontend was embedded, as opposed to the
// placeholder that keeps the Go build working before the first npm build.
func Built() bool {
	entries, err := fs.ReadDir(dist, "dist")
	if err != nil {
		return false
	}
	for _, e := range entries {
		if e.Name() == "assets" {
			return true
		}
	}
	return false
}

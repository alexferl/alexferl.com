package main

import (
	"context"
	"crypto/tls"
	"embed"
	"flag"
	"hash/fnv"
	"log"
	"net/http"
	"strconv"

	"github.com/a-h/templ"
	zcautocert "go.zerohttp.dev/contrib/extensions/autocert/v2"
	zchttp3 "go.zerohttp.dev/contrib/extensions/http3/v2"
	zcbrotli "go.zerohttp.dev/contrib/middleware/compress/brotli/v2"
	zczstd "go.zerohttp.dev/contrib/middleware/compress/zstd/v2"
	zh "go.zerohttp.dev/zerohttp/v2"
	"go.zerohttp.dev/zerohttp/v2/httpx"
	"go.zerohttp.dev/zerohttp/v2/middleware/compress"
	"go.zerohttp.dev/zerohttp/v2/middleware/etag"
	"go.zerohttp.dev/zerohttp/v2/middleware/securityheaders"
	"golang.org/x/crypto/acme/autocert"

	"alexferlcom/components"
)

//go:embed public
var staticFiles embed.FS

var csp = "default-src 'self'; script-src 'self'; connect-src 'self'; img-src 'self'; style-src 'self' https://cdnjs.cloudflare.com; font-src 'self' https://cdnjs.cloudflare.com; frame-ancestors 'self'; form-action 'self';"
var hosts = []string{"alexferl.com", "www.alexferl.com"}

func main() {
	local := flag.Bool("local", false, "run locally without TLS on :8080")
	localTLS := flag.Bool("local-tls", false, "run locally with TLS on :8443 (requires localhost+2.pem and localhost+2-key.pem)")
	flag.Parse()

	mgr := zcautocert.New(
		autocert.DirCache("/var/cache/certs"),
		hosts,
	)

	homeETag, err := pageETag(components.HomePage())
	if err != nil {
		log.Fatalf("hash home page: %v", err)
	}

	var app *zh.Server

	if *local {
		app = zh.New(
			zh.Config{
				HTTP: zh.HTTPConfig{Addr: "localhost:8080"},
				SecurityHeaders: securityheaders.Config{
					ContentSecurityPolicy: csp,
				},
			},
		)
	} else if *localTLS {
		h3Server := zchttp3.New(":8443", nil)

		app = zh.New(
			zh.Config{
				// Only the TLS listener runs in this mode.
				HTTP: zh.HTTPConfig{Enabled: new(false)},
				TLS: zh.TLSConfig{
					Addr:       "localhost:8443",
					CertFile:   "localhost+2.pem",
					KeyFile:    "localhost+2-key.pem",
					MinVersion: tls.VersionTLS13,
				},
				Extensions: zh.ExtensionsConfig{
					HTTP3Server: h3Server,
				},
				SecurityHeaders: securityheaders.Config{
					ContentSecurityPolicy: csp,
				},
			},
		)

		h3Server.Handler = app
	} else {
		h3Server := zchttp3.NewWithAutocert(":443", nil, mgr)

		app = zh.New(
			zh.Config{
				HTTP: zh.HTTPConfig{Addr: ":80"},
				TLS: zh.TLSConfig{
					Addr:          ":443",
					MinVersion:    tls.VersionTLS13,
					RedirectHosts: hosts,
				},
				Extensions: zh.ExtensionsConfig{
					AutocertManager: mgr,
					HTTP3Server:     h3Server,
				},
				SecurityHeaders: securityheaders.Config{
					ContentSecurityPolicy: csp,
					StrictTransportSecurity: securityheaders.StrictTransportSecurity{
						MaxAge:         31536000,
						PreloadEnabled: true,
					},
				},
			},
		)

		h3Server.Handler = app
	}

	app.Use(
		varyOn("/"),
		compress.New(compress.Config{
			Algorithms: []compress.Algorithm{
				"br",
				"zstd",
				compress.Gzip,
				compress.Deflate,
			},
			Providers: []compress.Provider{
				zcbrotli.Provider{},
				zczstd.Provider{},
			},
		}),
		etag.New(etag.Config{
			Validator: func(r *http.Request) (string, bool) {
				if r.URL.Path == "/" {
					return homeETag, true
				}
				return "", false
			},
		}),
	)

	app.FilesFS("/public/", staticFiles, "public")

	app.GET("/", zh.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
		w.Header().Set(httpx.HeaderContentType, httpx.MIMETextHTMLCharset)
		return components.HomePage().Render(r.Context(), w)
	}))

	app.NotFound(zh.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
		w.Header().Set(httpx.HeaderContentType, httpx.MIMETextHTMLCharset)
		w.WriteHeader(http.StatusNotFound)
		return components.NotFoundPage().Render(r.Context(), w)
	}))

	log.Fatal(app.Start(context.Background()))
}

// pageETag hashes a rendered static page once at startup, producing a weak
// validator that is known before any request is served. It is weak because the
// page is served with different content codings, and a strong validator would
// have to be unique per encoded representation. Pages that depend on request
// or volatile data must derive their validator from those inputs instead, or
// omit the ETag and use a different caching directive.
func pageETag(component templ.Component) (string, error) {
	h := fnv.New64a()
	if err := component.Render(context.Background(), h); err != nil {
		return "", err
	}
	return `W/"` + strconv.FormatUint(h.Sum64(), 16) + `"`, nil
}

// varyOn adds Vary: Accept-Encoding for path before the ETag middleware can
// answer If-None-Match with a 304. On that path the handler and the
// compression middleware do not run, so neither would add the header, but
// RFC 9110 requires a 304 to carry the Vary of the 200 it stands in for.
func varyOn(path string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == path {
				w.Header().Add(httpx.HeaderVary, httpx.HeaderAcceptEncoding)
			}
			next.ServeHTTP(w, r)
		})
	}
}

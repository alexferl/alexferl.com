package main

import (
	"context"
	"crypto/tls"
	"embed"
	"flag"
	"io"
	"log"
	"net/http"

	"github.com/alexferl/templaui/bulma"
	zcautocert "go.zerohttp.dev/contrib/extensions/autocert/v2"
	zchttp3 "go.zerohttp.dev/contrib/extensions/http3/v2"
	zcbrotli "go.zerohttp.dev/contrib/middleware/compress/brotli/v2"
	zczstd "go.zerohttp.dev/contrib/middleware/compress/zstd/v2"
	zh "go.zerohttp.dev/zerohttp/v2"
	"go.zerohttp.dev/zerohttp/v2/httpx"
	"go.zerohttp.dev/zerohttp/v2/middleware/compress"
	"go.zerohttp.dev/zerohttp/v2/middleware/etag"
	sh "go.zerohttp.dev/zerohttp/v2/middleware/securityheaders"
	"golang.org/x/crypto/acme/autocert"

	"alexferlcom/components"
)

//go:embed public
var staticFiles embed.FS

var hosts = []string{"alexferl.com", "www.alexferl.com"}

var contentSecurityPolicy = sh.DefaultCSP().
	ManifestSrc(sh.CSPSelf).
	String()

func main() {
	local := flag.Bool("local", false, "run locally without TLS on :8080")
	localTLS := flag.Bool("local-tls", false, "run locally with TLS on :8443 (requires localhost+2.pem and localhost+2-key.pem)")
	flag.Parse()

	homeETag, err := etag.WeakETag(func(w io.Writer) error {
		return components.HomePage().Render(context.Background(), w)
	})
	if err != nil {
		log.Fatalf("tag home page: %v", err)
	}

	cfg, h3Server := serverConfig(*local, *localTLS)
	app := zh.New(cfg)
	if h3Server != nil {
		h3Server.Handler = app
	}

	app.Use(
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
			Validator: etag.ByPath(map[string]string{"/": homeETag}),
			Vary:      []string{httpx.HeaderAcceptEncoding},
		}),
	)

	app.FilesFS("/public/", staticFiles, "public")
	app.FilesFS(components.BulmaLocalPrefix, bulma.FS(), "")

	app.GET("/", zh.HandlerFunc(homeHandler))
	app.NotFound(zh.HandlerFunc(notFoundHandler))

	log.Fatal(app.Start(context.Background()))
}

// serverConfig returns the configuration for the selected run mode. For modes
// that support HTTP/3, it also returns the HTTP/3 server, whose Handler must be
// set to the application once the application is created.
func serverConfig(local, localTLS bool) (zh.Config, *zchttp3.Server) {
	cfg := zh.Config{
		SecurityHeaders:    sh.Config{ContentSecurityPolicy: contentSecurityPolicy},
		StaticCacheControl: staticCacheControl,
	}

	switch {
	case local:
		cfg.HTTP = zh.HTTPConfig{Addr: "localhost:8080"}
		return cfg, nil

	case localTLS:
		// Only the TLS listener runs in this mode.
		cfg.HTTP = zh.HTTPConfig{Enabled: new(false)}
		cfg.TLS = zh.TLSConfig{
			Addr:       "localhost:8443",
			CertFile:   "localhost+2.pem",
			KeyFile:    "localhost+2-key.pem",
			MinVersion: tls.VersionTLS13,
		}
		h3Server := zchttp3.New(":8443", nil)
		cfg.Extensions.HTTP3Server = h3Server
		return cfg, h3Server

	default:
		mgr := zcautocert.New(autocert.DirCache("/var/cache/certs"), hosts)
		cfg.HTTP = zh.HTTPConfig{Addr: ":80"}
		cfg.TLS = zh.TLSConfig{
			Addr:          ":443",
			MinVersion:    tls.VersionTLS13,
			RedirectHosts: hosts,
		}
		cfg.Extensions.AutocertManager = mgr
		cfg.SecurityHeaders.StrictTransportSecurity = sh.StrictTransportSecurity{
			MaxAge:         31536000,
			PreloadEnabled: true,
		}
		h3Server := zchttp3.NewWithAutocert(":443", nil, mgr)
		cfg.Extensions.HTTP3Server = h3Server
		return cfg, h3Server
	}
}

// staticCacheControl gives the versioned Bulma stylesheet a long-lived cache
// and the other static assets a shorter one.
func staticCacheControl(name string, _ bool) string {
	if name == bulma.AssetPath {
		return "public, max-age=31536000, immutable"
	}
	return "public, max-age=3600"
}

func homeHandler(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set(httpx.HeaderContentType, httpx.MIMETextHTMLCharset)
	return components.HomePage().Render(r.Context(), w)
}

func notFoundHandler(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set(httpx.HeaderContentType, httpx.MIMETextHTMLCharset)
	w.WriteHeader(http.StatusNotFound)
	return components.NotFoundPage().Render(r.Context(), w)
}

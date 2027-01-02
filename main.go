package main

import (
	"context"
	"embed"
	"io"
	"log"
	"net/http"

	"github.com/alexferl/templaui/bulma"
	zcbrotli "go.zerohttp.dev/contrib/middleware/compress/brotli/v2"
	zczstd "go.zerohttp.dev/contrib/middleware/compress/zstd/v2"
	zh "go.zerohttp.dev/zerohttp/v2"
	"go.zerohttp.dev/zerohttp/v2/httpx"
	"go.zerohttp.dev/zerohttp/v2/middleware/compress"
	"go.zerohttp.dev/zerohttp/v2/middleware/etag"
	sh "go.zerohttp.dev/zerohttp/v2/middleware/securityheaders"

	"alexferlcom/components"
)

//go:embed public
var staticFiles embed.FS

var contentSecurityPolicy = sh.DefaultCSP().
	ManifestSrc(sh.CSPSelf).
	String()

func main() {
	assets, err := zh.NewAssets(staticFiles, zh.AssetConfig{
		Dir:    "public",
		Prefix: "/public/",
	})
	if err != nil {
		log.Fatalf("build assets: %v", err)
	}
	components.SetAssetResolver(assets.URL)

	homeETag, err := etag.WeakETag(func(w io.Writer) error {
		return components.HomePage().Render(context.Background(), w)
	})
	if err != nil {
		log.Fatalf("tag home page: %v", err)
	}

	app := zh.New(zh.Config{
		HTTP: zh.HTTPConfig{Addr: ":8080"},
		SecurityHeaders: sh.Config{
			ContentSecurityPolicy: contentSecurityPolicy,
			StrictTransportSecurity: sh.StrictTransportSecurity{
				MaxAge:            31536000,
				IncludeSubdomains: true,
				PreloadEnabled:    true,
			},
			// TLS terminates at the trusted load balancer, which sets X-Forwarded-Proto.
			TrustForwardedProto: new(true),
		},
		StaticCacheControl: staticCacheControl,
	})

	app.Use(
		etag.New(etag.Config{
			Validator: etag.ByPath(map[string]string{"/": homeETag}),
			Vary:      []string{httpx.HeaderAcceptEncoding},
		}),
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
	)

	app.AssetsFS(assets)
	app.FilesFS(components.BulmaLocalPrefix, bulma.FS(), "")

	app.GET("/", zh.HandlerFunc(homeHandler))
	app.NotFound(zh.HandlerFunc(notFoundHandler))

	log.Fatal(app.Start(context.Background()))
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

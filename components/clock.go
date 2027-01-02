package components

import (
	"time"
	// Embed the timezone database so Montreal dates work in distroless images.
	_ "time/tzdata"
)

// siteYear is the copyright year shown in the footer. Resolving it once in
// Montreal time keeps the precomputed home ETag and rendered page in
// agreement, even if the process stays up across a year boundary.
var siteYear = montrealYear(time.Now())

func montrealYear(t time.Time) string {
	loc, err := time.LoadLocation("America/Toronto")
	if err != nil {
		return t.Format("2006")
	}
	return t.In(loc).Format("2006")
}

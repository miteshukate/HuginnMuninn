package documents

// PreviewAllowlist defines content types that may be rendered inline in browser.
var PreviewAllowlist = map[string]bool{
	"application/pdf": true,
	"image/jpeg":      true,
	"image/png":       true,
	"image/gif":       true,
	"image/webp":      true,
	"image/svg+xml":   true,
	"text/plain":      true,
}

// IsPreviewable returns true if the content type may be served as an inline preview.
func IsPreviewable(contentType string) bool {
	return PreviewAllowlist[contentType]
}

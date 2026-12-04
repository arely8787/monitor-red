package web

import (
	"errors"
	"io/fs"
	"mime"
	"net/http"
	"net/url"
	"path"
	"strings"

	"github.com/gofiber/fiber/v3"
)

// Register adds the embedded site after the API and health routes.
func Register(app *fiber.App) {
	dist := frontend()
	if dist == nil {
		return
	}

	app.Use(func(c fiber.Ctx) error {
		if c.Method() != fiber.MethodGet && c.Method() != fiber.MethodHead {
			return c.Next()
		}
		requestPath, err := url.PathUnescape(string(c.Request().URI().PathOriginal()))
		if err != nil {
			return fiber.ErrNotFound
		}
		if reserved(requestPath) || reserved(c.Path()) {
			return c.Next()
		}

		name := strings.TrimPrefix(requestPath, "/")
		if name != "" {
			// Reject traversal and hidden files before looking up the original path.
			for _, part := range strings.Split(strings.TrimSuffix(name, "/"), "/") {
				if part == "" || strings.HasPrefix(part, ".") || strings.ContainsAny(part, "\\\x00") {
					return fiber.ErrNotFound
				}
			}
			info, err := fs.Stat(dist, strings.TrimSuffix(name, "/"))
			switch {
			case err == nil:
				if !info.Mode().IsRegular() || strings.HasSuffix(name, "/") {
					return fiber.ErrNotFound
				}
				return serve(c, dist, name)
			case !errors.Is(err, fs.ErrNotExist):
				return fiber.ErrInternalServerError
			}
			if path.Ext(strings.TrimSuffix(name, "/")) != "" ||
				name == "assets" || strings.HasPrefix(name, "assets/") {
				return fiber.ErrNotFound
			}
		}
		return serve(c, dist, "index.html")
	})
}

func reserved(requestPath string) bool {
	requestPath = strings.ToLower(requestPath)
	return strings.HasPrefix(requestPath, "/api") ||
		strings.HasPrefix(requestPath, "/healthz") ||
		strings.HasPrefix(requestPath, "/readyz")
}

func serve(c fiber.Ctx, dist fs.FS, name string) error {
	body, err := fs.ReadFile(dist, name)
	if err != nil {
		return fiber.ErrInternalServerError
	}
	extension := strings.ToLower(path.Ext(name))
	contentType := mime.TypeByExtension(extension)
	switch extension {
	case ".woff", ".woff2", ".ttf", ".otf":
		// Set font types even on systems without a MIME database.
		contentType = "font/" + extension[1:]
	}
	if contentType == "" {
		contentType = http.DetectContentType(body)
	}
	c.Set(fiber.HeaderContentType, contentType)
	c.Set("X-Content-Type-Options", "nosniff")
	if name == "index.html" {
		c.Set(fiber.HeaderCacheControl, "no-cache")
	}
	// Fiber suppresses the body for HEAD while retaining its Content-Length.
	return c.Send(body)
}

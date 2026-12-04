//go:build pulso_web

package web

import (
	"bytes"
	"io"
	"io/fs"
	"mime"
	"net/http/httptest"
	"os"
	"path"
	"strconv"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func TestEmbeddedFrontend(t *testing.T) {
	app := fiber.New()
	Register(app)
	check := func(method, route, mediaType string, want []byte) {
		t.Helper()
		res, err := app.Test(httptest.NewRequest(method, route, nil))
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		gotType, _, _ := mime.ParseMediaType(res.Header.Get("Content-Type"))
		if res.StatusCode != 200 || gotType != mediaType {
			t.Fatalf("%s %s: estado %d, MIME %q", method, route, res.StatusCode, gotType)
		}
		if method == "HEAD" {
			if len(body) != 0 || res.Header.Get("Content-Length") != strconv.Itoa(len(want)) {
				t.Fatalf("HEAD %s: cuerpo de %d bytes, longitud %q", route, len(body), res.Header.Get("Content-Length"))
			}
		} else if !bytes.Equal(body, want) {
			t.Fatalf("el cuerpo de %s difiere de la salida de Vite", route)
		}
	}

	index, err := os.ReadFile("dist/index.html")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(index, []byte("/assets/")) {
		t.Fatal("index.html no referencia el bundle de Vite")
	}
	for _, route := range []string{"/", "/alertas", "/dispositivos/1", "/reportes", "/configuracion", "/alertas/?pagina=2"} {
		check("GET", route, "text/html", index)
	}
	check("HEAD", "/dispositivos/1", "text/html", index)

	types := map[string]string{
		".js": "text/javascript", ".css": "text/css", ".woff": "font/woff",
		".woff2": "font/woff2", ".ttf": "font/ttf", ".svg": "image/svg+xml",
	}
	seen := make(map[string]bool)
	err = fs.WalkDir(os.DirFS("dist"), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		ext := path.Ext(name)
		mediaType, ok := types[ext]
		if entry.IsDir() || !ok {
			return nil
		}
		want, err := os.ReadFile("dist/" + name)
		if err != nil {
			return err
		}
		check("GET", "/"+name, mediaType, want)
		if !seen[ext] {
			check("HEAD", "/"+name, mediaType, want)
			seen[ext] = true
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, ext := range []string{".js", ".css", ".woff2", ".svg"} {
		if !seen[ext] {
			t.Errorf("el build de Vite no contiene archivos %s", ext)
		}
	}
}

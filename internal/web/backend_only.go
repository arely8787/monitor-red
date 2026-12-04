//go:build !pulso_web

package web

import "io/fs"

func frontend() fs.FS { return nil }

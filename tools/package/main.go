// Command package builds the upload zip of one service:
//
//	go run ./tools/package bot
//	go run ./tools/package cards
package main

import (
	"archive/zip"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
)

// zip path -> local path (file or directory)
var services = map[string]map[string]string{
	"bot": {
		"Dockerfile":      "Dockerfile",
		"discloud.config": "discloud.config",
	},
	"cards": {
		"Dockerfile":      "Dockerfile.cards",
		"discloud.config": "deploy/cards.discloud.config",
		"assets/cards":    "assets/cards",
		"assets/fonts":    "assets/fonts",
		"assets/member":   "assets/member",
	},
}

func main() {
	log.SetFlags(0)
	if len(os.Args) != 2 || services[os.Args[1]] == nil {
		log.Fatal("usage: go run ./tools/package bot|cards")
	}
	name := os.Args[1]
	files := services[name]
	for _, shared := range []string{".dockerignore", ".env", "go.mod", "go.sum", "cmd", "internal", "data"} {
		files[shared] = shared
	}

	out := filepath.Join("dist", name+".zip")
	if err := build(out, files); err != nil {
		log.Fatal(err)
	}
	log.Print("created ", out)
}

func build(out string, files map[string]string) (err error) {
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}()

	w := zip.NewWriter(f)
	for target, source := range files {
		err := filepath.WalkDir(source, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			rel, err := filepath.Rel(source, path)
			if err != nil {
				return err
			}
			dst, err := w.Create(filepath.ToSlash(filepath.Join(target, rel)))
			if err != nil {
				return err
			}
			src, err := os.Open(path)
			if err != nil {
				return err
			}
			defer src.Close()
			_, err = io.Copy(dst, src)
			return err
		})
		if err != nil {
			return err
		}
	}
	return w.Close()
}

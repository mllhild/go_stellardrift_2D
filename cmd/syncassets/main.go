// Command syncassets prepares game_content for running the game:
//
//   - game_content/stock: Kaiju's stock engine content (shaders, materials,
//     meshes, fonts, textures), copied flat, because the engine asks for these
//     files by bare name such as "unlit.material".
//   - game_content/graphics: a mirror of the PNG files in graphics/.
//
// Run it from the repository root once after cloning, and again whenever you
// update Kaiju or change the art:
//
//	go run ./cmd/syncassets
package main

import (
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	kaijuSrc := flag.String("kaiju", "../../kaiju/src", "path to the Kaiju engine's src folder")
	graphics := flag.String("graphics", "graphics", "folder with the game's PNG art")
	out := flag.String("out", "game_content", "content folder the game reads at runtime")
	flag.Parse()

	stockDir := filepath.Join(*out, "stock")
	n, err := syncStock(filepath.Join(*kaijuSrc, "editor", "editor_embedded_content", "editor_content"), stockDir)
	if err != nil {
		log.Fatalf("stock content: %v", err)
	}
	fmt.Printf("copied %d stock engine files to %s\n", n, stockDir)

	graphicsDir := filepath.Join(*out, "graphics")
	n, err = mirrorPNGs(*graphics, graphicsDir)
	if err != nil {
		log.Fatalf("graphics: %v", err)
	}
	fmt.Printf("copied %d PNG files to %s\n", n, graphicsDir)
}

// syncStock copies every stock file into dst without its folders. It follows
// the rules of Kaiju's own standalone game (main.test.go): skip the top-level
// "editor" folder and the shader sources in "renderer/src".
func syncStock(src, dst string) (int, error) {
	if _, err := os.Stat(src); err != nil {
		return 0, fmt.Errorf("cannot find Kaiju stock content (use -kaiju to point at kaiju/src): %w", err)
	}
	files := map[string]string{} // flat name -> source path
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel == "editor" || strings.HasSuffix(rel, "renderer/src") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.Contains(rel, "/") {
			return nil // loose files at the top level are not content
		}
		name := d.Name()
		if prev, dup := files[name]; dup {
			return fmt.Errorf("two stock files share the name %q: %s and %s", name, prev, path)
		}
		files[name] = path
		return nil
	})
	if err != nil {
		return 0, err
	}
	if err := os.RemoveAll(dst); err != nil {
		return 0, err
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return 0, err
	}
	for name, path := range files {
		if err := copyFile(path, filepath.Join(dst, name)); err != nil {
			return 0, err
		}
	}
	return len(files), nil
}

// mirrorPNGs copies src/**/*.png to dst, keeping the folder structure.
func mirrorPNGs(src, dst string) (int, error) {
	if err := os.RemoveAll(dst); err != nil {
		return 0, err
	}
	count := 0
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".png") {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		count++
		return copyFile(path, target)
	})
	return count, err
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0o644)
}

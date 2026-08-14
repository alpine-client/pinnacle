package main

import (
	"os"
	"path/filepath"
	"strings"
)

const maxJavaSearchDepth = 16

func (sys OperatingSystem) javaExecutable() string {
	if sys == Windows {
		return "javaw.exe"
	}
	return "java"
}

// javaFallbackExecutable is the console java binary.
func (sys OperatingSystem) javaFallbackExecutable() string {
	if sys == Windows {
		return "java.exe"
	}
	return "java"
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// isWithin reports whether target stays inside parent.
func isWithin(parent string, target string) bool {
	rel, err := filepath.Rel(parent, target)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator))
}

// findJavaDir walks root for a "bin" directory. It mirrors the
// launcher's behavior with skipFirstLevel included, both share
// jre/<major>/extracted and must resolve to the same binary.
func (p *Pinnacle) findJavaDir(root string, level int) (string, bool) {
	if level > maxJavaSearchDepth {
		return "", false
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		return "", false
	}

	skipFirstLevel := p.os == Mac && level == 0
	for _, entry := range entries {
		dir := filepath.Join(root, entry.Name())

		// Stat to follow symlinks, matching java.io.File#isDirectory.
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() {
			continue
		}

		if entry.Name() == "bin" && !skipFirstLevel {
			return dir, true
		}

		if found, ok := p.findJavaDir(dir, level+1); ok {
			return found, true
		}
	}

	return "", false
}

// javaPath returns the java binary inside jre/17/extracted.
func (p *Pinnacle) javaPath() (string, bool) {
	binDir, ok := p.findJavaDir(p.alpinePath("jre", "17", "extracted"), 0)
	if !ok {
		return "", false
	}
	return filepath.Join(binDir, p.os.javaExecutable()), true
}

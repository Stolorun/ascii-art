package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const bannerHeight = 8

func bannerFilePath(name string) string {
	switch name {
	case "shadow":
		return filepath.Join("Banners", "shadow.txt")
	case "thinkertoy":
		return filepath.Join("Banners", "thinkertoy.txt")
	default:
		return filepath.Join("Banners", "standard.txt")
	}
}

func loadBanner(name string) (map[rune][]string, error) {
	path := bannerFilePath(name)
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read banner file %q: %w", path, err)
	}

	blocks := strings.Split(strings.ReplaceAll(string(content), "\r\n", "\n"), "\n\n")
	if len(blocks) != 95 {
		return nil, fmt.Errorf("unexpected banner block count %d for %q", len(blocks), path)
	}

	font := make(map[rune][]string, len(blocks))
	for index, block := range blocks {
		lines := strings.Split(strings.TrimSuffix(block, "\n"), "\n")
		if len(lines) == bannerHeight+1 && lines[0] == "" {
			lines = lines[1:]
		}
		if len(lines) < bannerHeight {
			for len(lines) < bannerHeight {
				lines = append(lines, "")
			}
		}
		if len(lines) != bannerHeight {
			return nil, fmt.Errorf("banner glyph %d in %q has %d lines", index, path, len(lines))
		}
		font[rune(32+index)] = lines
	}

	return font, nil
}

func asciiArt(text, banner string) (string, error) {
	font, err := loadBanner(banner)
	if err != nil {
		return "", err
	}

	var builder strings.Builder
	runes := []rune(text)
	for row := 0; row < bannerHeight; row++ {
		for i, r := range runes {
			glyph, ok := font[r]
			if !ok {
				return "", fmt.Errorf("unsupported character: %q", r)
			}
			builder.WriteString(glyph[row])
			if i < len(runes)-1 {
				builder.WriteByte(' ')
			}
		}
		if row < bannerHeight-1 {
			builder.WriteByte('\n')
		}
	}

	return builder.String(), nil
}

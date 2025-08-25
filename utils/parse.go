package utils

import (
	"bufio"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func ParseSumLine(line string) (hexDigest, filename, algo string, err error) {
	fields := strings.Fields(line)
	if len(fields) < 2 {
		return "", "", "", errors.New("bad format: need '<hex>  <filename>'")
	}
	hexDigest = fields[0]
	// reconstruct filename including spaces
	filename = strings.TrimSpace(line[len(hexDigest):])
	filename = strings.TrimLeft(filename, " \t")

	switch len(hexDigest) {
	case 64:
		algo = "sha256"
	case 128:
		algo = "sha512"
	default:
		ext := strings.ToLower(filepath.Ext(filename))
		if ext == ".sha256" {
			algo = "sha256"
		} else if ext == ".sha512" {
			algo = "sha512"
		} else {
			return "", "", "", fmt.Errorf("unknown digest length (%d hex chars)", len(hexDigest))
		}
	}
	return hexDigest, filename, algo, nil
}

func FileHash(path, algo string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	var h hash.Hash
	switch strings.ToLower(algo) {
	case "sha256":
		h = sha256.New()
	case "sha512":
		h = sha512.New()
	default:
		return "", fmt.Errorf("unsupported algo: %s", algo)
	}

	if _, err := io.Copy(h, bufio.NewReaderSize(f, 1<<20)); err != nil { // 1 MiB buffer
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func Fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"runtime"
	"strings"
)

const instanceNameBase = "global-clock"

func shortDirHash(dir string) string {
	fold := dir
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		fold = strings.ToLower(dir)
	}
	sum := sha256.Sum256([]byte(fold))
	return hex.EncodeToString(sum[:8])
}

func dataDirInstanceName(dataDir string) string {
	if dataDir == "" {
		return ""
	}
	return instanceNameBase + "-" + shortDirHash(dataDir)
}

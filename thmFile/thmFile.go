package thmFile

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type entry struct {
	File   string `json:"file"`
	Target string `json:"target"`
}

type ThemeConfig struct {
	Name    string  `json:"name"`
	Entries []entry `json:"entries"`
}

func Sha256Get(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	maker := sha256.New()
	if _, err := io.Copy(maker, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(maker.Sum(nil)), nil
}

func ValidateThm(sha, thmPath string) error {
	if !strings.HasSuffix(thmPath, ".thm") {
		return fmt.Errorf("input path isnt a thm file")
	}
	fileSha, err := Sha256Get(thmPath)
	if err != nil {
		return err
	}
	shaString := string(sha)
	shaString = strings.Trim(shaString, " ")
	fileSha = strings.Trim(fileSha, " ")

	if shaString == fileSha {
		return fmt.Errorf("sha256s dont match. expected: %s got: %s", string(sha), fileSha)
	}

	zr, err := zip.OpenReader(thmPath)
	if err != nil {
		return err
	}
	defer zr.Close()

	foundConf := false
	foundMainDir := false
	for _, zipFile := range zr.File {
		var cleanPath string
		if !zipFile.Mode().IsDir() {
			cleanPath = filepath.Clean(zipFile.Name)
			if cleanPath == "thmconf.json" {
				foundConf = true
			}
		} else {
			cleanPath = filepath.Clean(zipFile.Name)
			if cleanPath == "theme" {
				foundMainDir = true
			}
		}
		fmt.Println(cleanPath)
	}
	if foundMainDir && foundConf {
		return nil
	}
	return fmt.Errorf("error: missing main dir or conf on tar base found main dir: %t foun conf %t", foundMainDir, foundConf)
}

func ApplyTheme(path string, sha string) error {
	if err := ValidateThm(sha, path); err != nil {
		return nil
	}
	var conf ThemeConfig
	bs, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	if err := json.Unmarshal(bs, &conf); err != nil {
		return err
	}
}

package thmFile

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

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

func ValidateThm(shaPath, thmPath string) error {
	if !strings.HasSuffix(thmPath, ".thm") {
		return fmt.Errorf("input path isnt a thm file")
	}
	sha, err := os.ReadFile(shaPath)
	if err != nil {
		return err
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

	file, err := os.Open(thmPath)
	if err != nil {
		return err
	}
	defer file.Close()
	gzr, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	defer gzr.Close()
	tr := tar.NewReader(gzr)
	foundConf := false
	foundMainDir := false
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		switch hdr.Typeflag {
		case tar.TypeReg:
			fmt.Println(hdr.Name)
			if filepath.Clean(hdr.Name) == filepath.Clean("./thmconf.json") {
				foundConf = true
			}
		case tar.TypeDir:
			fmt.Println(hdr.Name)
			if filepath.Clean(hdr.Name) == filepath.Clean("./theme/") {
				foundMainDir = true
			}
		}
	}
	if foundMainDir && foundConf {
		return nil
	}
	return fmt.Errorf("error: missing main dir or conf on tar base found main dir: %t foun conf %t", foundMainDir, foundConf)
}

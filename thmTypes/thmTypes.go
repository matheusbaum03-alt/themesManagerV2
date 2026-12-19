package thmtypes

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

type FileEntry struct {
	Input  string `json:"input"`
	Output string `json:"output"`
	Type   string `json:"type"`
}

type Theme struct {
	Entries  []FileEntry `json:"entries"`
	Reloads  []string    `json:"reload"`
	ToRemove []string    `json:"toRemove"`
}

// done

func (fe FileEntry) Apply() error {
	if fe.Type == "dir" {
		err := os.MkdirAll(fe.Output, 0o755)
		if err != nil {
			return err
		}
		return nil
	}
	in, err := os.Open(fe.Input)
	if err != nil {
		return err
	}
	defer func() {
		err := in.Close()
		if err != nil {
			fmt.Println("Warning: " + err.Error())
		}
	}()

	out, err := os.Create(fe.Output)
	if err != nil {
		return err
	}
	defer func() {
		err := out.Close()
		if err != nil {
			fmt.Println("Warning: " + err.Error())
		}
	}()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return nil
}

func (thm Theme) Apply(themeRoot string) error {
	err := os.Chdir(themeRoot)
	if err != nil {
		return err
	}
	var errs []error
	for _, fileEntry := range thm.Entries {
		err := fileEntry.Apply()
		errs = append(errs, err)
	}
	for _, reload := range thm.Reloads {
		cmd := exec.Command("bash", "-c", reload)
		err := cmd.Run()
		errs = append(errs, err)
	}
	happened := false
	for _, err := range errs {
		if err != nil {
			fmt.Println(err.Error())
			happened = true
		}
	}
	if happened {
		return fmt.Errorf("the previous errors happened during application of the theme skipping files to be removed")
	}
	for _, rmed := range thm.ToRemove {
		stat, err := os.Stat(rmed)
		if err != nil {
			return err
		}
		if stat.IsDir() {
			fmt.Printf("Warning: %s is a directory refusing to remove\n", rmed)
			continue
		}
		err = os.Remove(rmed)
		if err != nil {
			return err
		}
	}
	return nil
}

// done

func MakeTheme(reloads, toRemove, inputs []string, themeName string) (Theme, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Theme{}, err
	}
	themeRoot := filepath.Join(home, "themes", themeName)
	err = os.MkdirAll(filepath.Join(home, "themes", themeName), 0o744)
	if err != nil {
		return Theme{}, err
	}
	var entries []FileEntry
	for i, in := range inputs {
		st, err := os.Stat(in)
		if err != nil {
			return Theme{}, err
		}
		if st.IsDir() {
			entries = append(entries, FileEntry{
				Input:  "",
				Output: in,
				Type:   "dir",
			})
			continue
		} else if st.Mode().IsRegular() {
			fmt.Println("Warning weird input file ignoring")
			continue
		}
		path := filepath.Join(themeRoot, fmt.Sprintf("file%d", i), filepath.Base(in))
		entries = append(entries, FileEntry{
			Input:  in,
			Output: path,
			Type:   "file",
		})
		err = os.MkdirAll(filepath.Dir(path), 0o755)
		if err != nil {
			fmt.Println("Warning incomplete theme")
			return Theme{}, err
		}
		cred, err := os.Create(path)
		if err != nil {
			return Theme{}, err
		}
		defer func() {
			err := cred.Close()
			if err != nil {
				fmt.Println("Warning: " + err.Error())
			}
		}()
		inputFile, err := os.Open(in)
		if err != nil {
			return Theme{}, err
		}
		defer func() {
			err := inputFile.Close()
			if err != nil {
				fmt.Println("Warning: " + err.Error())
			}
		}()
		if _, err := io.Copy(cred, inputFile); err != nil {
			return Theme{}, err
		}

	}
	conf, err := os.Create(filepath.Join(themeRoot, "theme.json"))
	if err != nil {
		return Theme{}, err
	}
	defer func() {
		err := conf.Close()
		if err != nil {
			fmt.Println("Warning: " + err.Error())
		}
	}()
	ft := Theme{
		Entries:  entries,
		Reloads:  reloads,
		ToRemove: toRemove,
	}
	b, err := json.MarshalIndent(ft, "", "  ")
	if err != nil {
		return Theme{}, err
	}
	_, err = conf.Write(b)
	if err != nil {
		return Theme{}, err
	}
	return ft, nil
}

func (thm *Theme) ReadTheme(name string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	themeConf := filepath.Join(home, "theme", name, "theme.json")
	conf, err := os.ReadFile(themeConf)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(conf, thm); err != nil {
		return err
	}
	return nil
}

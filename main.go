package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	thmtypes "themes/thmTypes"
)

func argParse() (string, []string, []string, []string) {
	name := os.Args[2]
	var toRemove []string
	var temp []string
	var files []string
	var reload []string
	for i := len(os.Args) - 1; i > 0; i-- {
		arg := os.Args[i]
		if arg != "-rm" && arg != "-f" && arg != "-re" {
			temp = append(temp, arg)
		}
		if arg == "-rm" {
			copy(toRemove, temp)
			temp = []string{}
		}
		if arg == "-f" {
			copy(files, temp)
			temp = []string{}
		}
		if arg == "-re" {
			copy(reload, temp)
			temp = []string{}
		}
	}
	return name, toRemove, reload, files
}

func main() {
	if len(os.Args) < 3 {
		fmt.Printf("themes use make or apply theme\nuses\n  apply: themes apply <theme name>\n  make: -f [files added in theme] -rm [files removed for the theme] -re [commands for reload]")
		return
	}
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err.Error())
	}
	themesRoot := filepath.Join(home, "themes")
	if os.Args[1] == "apply" {
		themeDirs, err := os.ReadDir(themesRoot)
		if err != nil {
			log.Fatal(err.Error())
		}
		exists := false
		for _, themeDir := range themeDirs {
			if !themeDir.IsDir() {
				fmt.Println("Error file in themes all should be dirs")
				err = os.Remove(filepath.Join(themesRoot, themeDir.Name()))
				if err != nil {
					log.Fatal(err.Error())
				}
				continue
			}
			if themeDir.Name() == os.Args[2] {
				exists = true
				break
			}
		}
		if !exists {
			log.Fatal("Error theme not found is it at ~/themes? if your intention is to make a theme use themes make...")
		}
		var thm thmtypes.Theme
		err = thm.ReadTheme(os.Args[2])
		if err != nil {
			log.Fatal(err.Error())
		}
		err = thm.Apply(filepath.Join(themesRoot, os.Args[2]))
		if err != nil {
			log.Fatal(err.Error())
		}
	} else if os.Args[1] == "make" {
		name, rmed, reload, files := argParse()
		final, err := thmtypes.MakeTheme(reload, rmed, files, name)
		if err != nil {
			log.Fatal(err.Error())
		}
		fmt.Println("New Theme Info:")
		fmt.Println("  Output files:")
		for _, s := range final.Entries {
			fmt.Println("    " + s.Output)
		}
		fmt.Println("  Removed Files:")
		for _, S := range final.ToRemove {
			fmt.Println("    " + S)
		}
		fmt.Println("  Reloads:")
		for _, s := range final.Reloads {
			fmt.Println("    " + s)
		}
	} else {
		fmt.Println("Unknown command")
	}
}

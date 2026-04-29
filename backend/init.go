package backend

import (
	"embed"
	"errors"
	"fmt"
	"io"
	"strings"
)

type File struct {
	content        string
	contentLines   []string
	artWordPerLine []string
}

//go:embed assets
var assets embed.FS

func (f *File) PrintContentAsAscii(w io.Writer) {
	for _, wordsPerLine := range f.artWordPerLine {
		if wordsPerLine == "" {
			fmt.Println()
			continue
		}
		for line := 1; line < 9; line++ {
			for i := 0; i < len(wordsPerLine); i++ {
				char := wordsPerLine[i]
				//ensuring its printable character
				if int(char) < 32 || int(char) > 126 {
					continue
				}
				startIdx := int((char - 32)) * 9
				fmt.Fprint(w, string(f.contentLines[startIdx+line]))
			}
			fmt.Fprintln(w)
		}
	}

}

func InitAscii(text, banner string, w io.Writer) error {
	// checking if the argument isn't empty and contains at least a character
	if banner == "" || len(text) < 1 {
		return errors.New("banner File or text empty or missing")
	}

	filePath := "assets/" + banner + ".txt"
	bannerFileContent, err := assets.ReadFile(filePath)

	// checking if file was loaded properly
	if err != nil || len(bannerFileContent) == 0 {
		return err
	}

	var file File

	// assigning the read content to the File struct
	file.content = strings.ReplaceAll(string(bannerFileContent), "\r\n", "\n")

	// splitting files into lines
	file.contentLines = strings.Split(file.content, "\n")

	// splitting art word into lines
	artWord := strings.ReplaceAll(text, "\\n", "\n")

	// checking if it is only \n and handling appropriately
	if len(artWord) == 1 && artWord == "\n" {
		artWord = ""
	}

	file.artWordPerLine = strings.Split(artWord, "\n")

	// printing char
	file.PrintContentAsAscii(w)

	return nil

}

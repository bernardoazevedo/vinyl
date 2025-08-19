package file

import (
	"bufio"
	"os"
)

func readFile(pathToFile string) (string, error) {
	text := ""
	
	file, err := os.Open(pathToFile)
	if err != nil {
		return text, err
	}
	defer file.Close()

	r := bufio.NewReader(file)

	for {
		line, _, err := r.ReadLine()
		if len(line) > 0 {
			text += string(line)+"\n"
		}
		if err != nil {
			break
		}
	}

	return text, nil
}

func writeFile(text string, pathToFile string) (error) {
    file, err := os.Create(pathToFile)
    if err != nil {
		return err
	} 
    defer file.Close()

    w 	  := bufio.NewWriter(file)
    _, err = w.WriteString(text)
    if err != nil {
		return err
	} 

    w.Flush()
	return nil
} 
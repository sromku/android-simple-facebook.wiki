package main

import (
	"bufio"
	"fmt"
	"io/ioutil"
	"os"
	"strings"
)

func main() {
	// This is the template of _sidebar
	templateFile, err := os.Open("_Sidebar.md")
	if err != nil {
		// err is printable
		// elements passed are separated by space automatically
		fmt.Println("Error:", err)
		return
	}
	defer templateFile.Close()

	// Iterate over all folders and add create there the right _Sidebar.md (fuck performance, it should only work)
	files, _ := ioutil.ReadDir("../en/")
	for _, f := range files {

		if f.IsDir() {
			// take the file name that is the feature
			fileName := f.Name()

			// create right _Sidebar.md for this feature
			createSideBar(templateFile, fileName, "../en/"+fileName+"/_Sidebar.md")
		}
	}
}

func createSideBar(template *os.File, featureName string, outputFileName string) {
	lines, titleLine, featureLine, err := readLines(template.Name(), featureName)
	if err != nil {
		fmt.Println("Error:", err)
	}

	for i, line := range lines {
		fmt.Println(i, line)
	}

	if err := writeLines(lines, titleLine, featureLine, outputFileName); err != nil {
		fmt.Println("Error:", err)
	}
}

func readLines(path string, featureName string) ([]string, int, int, error) {
	titleLine := 0
	featureLine := 0
	file, err := os.Open(path)
	if err != nil {
		return nil, 0, 0, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	i := 0
	j := 0
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "*") {
			j = i
		}
		if strings.Contains(line, "("+featureName+")") {
			featureLine = i
			titleLine = j
		}
		lines = append(lines, line)
		i++
	}
	return lines, titleLine, featureLine, scanner.Err()
}

// writeLines writes the lines to the given file.
func writeLines(lines []string, titleLine int, featureLine int, path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	w := bufio.NewWriter(file)
	i := 0
	for _, line := range lines {
		if titleLine == i {
			line = line + " :small_red_triangle_down:"
		}
		if featureLine == i {
			line = markFeature(line)
		}
		fmt.Fprintln(w, line)
		i++
	}
	return w.Flush()
}

func markFeature(line string) string {
	line = strings.Replace(line, "[", "[**", 1)
	line = strings.Replace(line, "]", "**]", 1)
	return line + " :point_left:"
}

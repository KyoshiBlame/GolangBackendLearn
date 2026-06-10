package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

func ExtractLog(inputFileName string, start, end time.Time) ([]string, error) {
	file, err := os.OpenFile(inputFileName, os.O_RDWR, 0600)
	if err != nil {
		return []string{}, err
	}
	defer file.Close()
	workSl := map[int][]string{}
	cnt := 1
	ScannerFile := bufio.NewScanner(file)
	for ScannerFile.Scan() {
		str := ScannerFile.Text()
		workSl[cnt] = strings.Split(str, " ")
		cnt++
	}
	layout := "02.01.2006"

	res := []string{}

	for _, val := range workSl {
		parsTime, _ := time.Parse(layout, val[0])
		if parsTime.After(start) && parsTime.Before(end) || parsTime.Equal(end) || parsTime.Equal(start) {
			tm := strings.Join(val, " ")
			res = append(res, tm)
		}
	}

	if len(res) == 0 {
		return []string{}, fmt.Errorf("No elements")
	}
	return res, nil
}

func main() {
	layout := "02.01.2006"
	start, err := time.Parse(layout, "13.12.2022")
	if err != nil {
		panic(err)
	}

	end, err := time.Parse(layout, "15.12.2022")
	if err != nil {
		panic(err)
	}

	result, err := ExtractLog("WorkSpace", start, end)
	if err != nil {
		fmt.Errorf("err", err)
	}

	for _, val := range result {
		fmt.Println(val)
	}
}

func ReadContent(filename string) string {
	file, err := os.OpenFile(filename, os.O_RDWR, 0600)
	defer file.Close()
	if err != nil {
		return ""
	}
	data := make([]byte, 3024)
	n, err := file.Read(data)
	if err != nil {
		return ""
	}
	return string(data[:n])
}

func ModifyFile(filename string, pos int, val string) {
	file, err := os.OpenFile(filename, os.O_RDWR, 0600)
	defer file.Close()
	if err != nil {
		fmt.Println("error")
	}
	s := int64(pos)
	file.Seek(s, 0)
	file.WriteString(val)
}

func LineByNum(inputFilename string, lineNum int) string {
	file, err := os.OpenFile(inputFilename, os.O_RDWR, 0600)
	defer file.Close()
	if err != nil {
		return ""
	}
	fileScanner := bufio.NewScanner(file)
	cnt := 1
	for fileScanner.Scan() {
		if cnt == lineNum+1 {
			return fileScanner.Text()
		}
		cnt++
	}
	return ""
}

func CopyFilePart(inputFilename, outFileName string, startpos int) error {
	inFile, err := os.OpenFile(inputFilename, os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	os.Create(outFileName)
	outFile, err := os.OpenFile(outFileName, os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	data := make([]byte, 3024)
	n, err := inFile.Read(data)
	if err != nil && err != io.EOF {
		return err
	}
	defer func() {
		inFile.Close()
		outFile.Close()
	}()
	_, err = outFile.Write(data[startpos:n])
	if err != nil {
		return err
	}
	return nil
}

func CopyFile(inputFilename, outFileName string, startpos int64) error {
	inFile, err := os.OpenFile(inputFilename, os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	os.Create(outFileName)
	outFile, err := os.OpenFile(outFileName, os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer func() {
		outFile.Close()
		inFile.Close()
	}()
	scannerFile := bufio.NewScanner(inFile)
	for scannerFile.Scan() {
		outFile.WriteString(scannerFile.Text() + "\n")
	}
	return nil
}

func openFileDefualt(nameFile string) string {
	file, err := os.OpenFile(nameFile, os.O_RDWR, 0600)
	defer file.Close()
	if err != nil {
		panic(err)
	}
	data := make([]byte, 1024)
	if _, err := file.Read(data); err != nil {
		panic(err)
	}
	return string(data)
}

func OpenFileScanRead(nameFile string) {
	file, err := os.OpenFile(nameFile, os.O_RDWR, 0600)
	if err != nil {
		panic(err)
	}
	fileScanner := bufio.NewScanner(file) //чтение построчно
	for fileScanner.Scan() {
		fmt.Println(fileScanner.Text())
	}
}

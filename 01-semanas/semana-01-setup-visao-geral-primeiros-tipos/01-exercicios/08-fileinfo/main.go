package main

import (
	"fmt"
	"os"
)

var filePath string = "E:\\go_estudo\\README.md"

func main() {
	fmt.Println("// =========================")
	fmt.Println("// FileInfo")
	fmt.Println("// =========================")

	info, err := fileInfo(filePath)
	printFileInfo(info, err)
}

func fileInfo(path string) (os.FileInfo, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return nil, err
	}

	return info, nil
}

func printFileInfo(info os.FileInfo, err error) {
	if err != nil {
		fmt.Println("Erro ao obter informações do arquivo:", err)
		return
	}

	fmt.Println("Nome do arquivo:", info.Name())
	fmt.Println("Tamanho do arquivo:", info.Size(), "bytes")
	fmt.Println("Permissões do arquivo:", info.Mode())
	fmt.Println("Data de modificação:", info.ModTime().Format("02/01/2006 15:04:05"))
}

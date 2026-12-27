package main

import (
	"embed"
	_ "embed" // wajib import ini
	"fmt"
	"io/fs"
	"os"
)

//go:embed tests/version.txt
var version string

//go:embed tests/terakado_butta.jpg
var image []byte

//go:embed tests/assets/*.txt
var files embed.FS

func main() {
	fmt.Println(version)

	err := os.WriteFile("terakado_butta_embed_main.jpg", image, fs.ModePerm) // membuat file baru dari binary yang sudah di embed, dengan fs.ModePerm/ meminta izin permission ke file system
	if err != nil {
		panic(err)
	}

	entries, _ := files.ReadDir("assets") // membaca directory assets
	for _, entry := range entries { // perulangan
		if !entry.IsDir() { // cek jika bukan directory
			fmt.Println(entry.Name()) // tampilkan nama file
			fill, _ := os.ReadFile("assets/" + entry.Name()) // baca isi file nya
			fmt.Println("The content is : ", string(fill)) // tampilkan isi file nya
		}
	}
}
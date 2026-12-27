package tests

import (
	"embed"
	_ "embed" // wajib import ini
	"fmt"
	"io/fs"
	"os"
	"testing"
)

// dibawah adalah perintah untuk embed file ke string
//go:embed version.txt
var version string // hasil embed akan di simpan di variabel dengan tipe data string


//go:embed version.txt
var version2 string // boleh embed bekali kali walaupun file nya sama

func TestEmbed(t *testing.T) {
	fmt.Println(version) // tampilkan hasil yang sudah di embed
	fmt.Println(version2) // tampilkan hasil yang sudah di embed
}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestEmbed$ pzn-belajar-golang-embed/tests

// === RUN   TestEmbed
// SNAPSHOT v1.0.0
// SNAPSHOT v1.0.0
// --- PASS: TestEmbed (0.00s)
// PASS
// ok      pzn-belajar-golang-embed/tests  1.054s




//go:embed terakado_butta.jpg
var logo []byte // menyimpan hasil embed ke slice byte

func TestByte(t *testing.T){
	err := os.WriteFile("terakado_butta_embed.jpg", logo, fs.ModePerm) // membuat file baru dari binary yang sudah di embed, dengan fs.ModePerm/ meminta izin permission ke file system
	if err != nil {
		panic(err)
	}

}


//go:embed assets/r.txt
//go:embed assets/i.txt
//go:embed assets/o.txt
var assets embed.FS

func TestEmbedMultipleFiles(t *testing.T) {
	r, _ := assets.ReadFile("assets/r.txt") // baca pake file sistem 
	fmt.Println(string(r)) // ubah binary ke string lalu tampilkan

	i, _ := assets.ReadFile("assets/i.txt")
	fmt.Println(string(i))	

	o, _ := assets.ReadFile("assets/o.txt")
	fmt.Println(string(o))	
}




# Go-Lang Embed
[https://docs.google.com/presentation/d/1d7NZMrQwDvwRYZzqVgQKOAPuw_f7HEcIQdI6Rfvd2G4](https://docs.google.com/presentation/d/1d7NZMrQwDvwRYZzqVgQKOAPuw_f7HEcIQdI6Rfvd2G4)

---

# My Learning Curve
1. [https://github.com/RIOKOWI/pzn-belajar-golang-dasar](https://github.com/RIOKOWI/pzn-belajar-golang-dasar)
2. [https://github.com/RIOKOWI/pzn-belajar-golang-standard-library](https://github.com/RIOKOWI/pzn-belajar-golang-standard-library)
3. [https://github.com/RIOKOWI/go-say-hello](https://github.com/RIOKOWI/go-say-hello)
4. [https://github.com/RIOKOWI/pzn-belajar-golang-modules](https://github.com/RIOKOWI/pzn-belajar-golang-modules)
5. [https://github.com/RIOKOWI/pzn-belajar-golang-unit-test](https://github.com/RIOKOWI/pzn-belajar-golang-unit-test)
6. [https://github.com/RIOKOWI/pzn-belajar-golang-goroutines](https://github.com/RIOKOWI/pzn-belajar-golang-goroutines)
7. [https://github.com/RIOKOWI/pzn-belajar-golang-context](https://github.com/RIOKOWI/pzn-belajar-golang-context)
8. [https://github.com/RIOKOWI/pzn-belajar-golang-database-mysql](https://github.com/RIOKOWI/pzn-belajar-golang-database-mysql)
9. [https://github.com/RIOKOWI/pzn-belajar-golang-embed](https://github.com/RIOKOWI/pzn-belajar-golang-embed)
10. [https://github.com/RIOKOWI/pzn-belajar-golang-web](https://github.com/RIOKOWI/pzn-belajar-golang-web)
11. [https://github.com/RIOKOWI/pzn-belajar-golang-http-router](https://github.com/RIOKOWI/pzn-belajar-golang-http-router)
12. [https://github.com/RIOKOWI/pzn-belajar-golang-json](https://github.com/RIOKOWI/pzn-belajar-golang-json)
13. [https://github.com/RIOKOWI/pzn-belajar-golang-restful-api](https://github.com/RIOKOWI/pzn-belajar-golang-restful-api)
14. [https://github.com/RIOKOWI/pzn-belajar-golang-dependency-injection](https://github.com/RIOKOWI/pzn-belajar-golang-dependency-injection)
15. [https://github.com/RIOKOWI/pzn-belajar-golang-logging](https://github.com/RIOKOWI/pzn-belajar-golang-logging)
16. [https://github.com/RIOKOWI/pzn-belajar-golang-generics](https://github.com/RIOKOWI/pzn-belajar-golang-generics)
17. [https://github.com/RIOKOWI/pzn-belajar-golang-database-migration](https://github.com/RIOKOWI/pzn-belajar-golang-database-migration)
18. [https://github.com/RIOKOWI/pzn-belajar-golang-validation](https://github.com/RIOKOWI/pzn-belajar-golang-validation)
19. [https://github.com/RIOKOWI/pzn-belajar-golang-viper](https://github.com/RIOKOWI/pzn-belajar-golang-viper)
20. [https://github.com/RIOKOWI/pzn-belajar-golang-fiber](https://github.com/RIOKOWI/pzn-belajar-golang-fiber)
21. [https://github.com/RIOKOWI/pzn-belajar-golang-gorm](https://github.com/RIOKOWI/pzn-belajar-golang-gorm)
22. [https://github.com/RIOKOWI/pzn-belajar-golang-redis](https://github.com/RIOKOWI/pzn-belajar-golang-redis)


---



# Pengenalan Embed Package
## Embed Package
- Sejak Golang versi 1.16, terdapat package baru dengan nama embed
- Package embed adalah fitur baru untuk mempermudah membaca isi file pada saat compile time secara otomatis dimasukkan isi file nya dalam variable
- [https://golang.org/pkg/embed/](https://golang.org/pkg/embed/)

## Cek Versi Golang
```bash
go version
```

## Cara Embed File
- Untuk melakukan embed file ke variable, kita bisa mengimport package embed terlebih dahulu
- Selajutnya kita bisa tambahkan komentar //go:embed diikuti dengan nama file nya, diatas variable yang kita tuju
- Variable yang dituju tersebut nanti secara otomatis akan berisi konten file yang kita inginkan secara otomatis ketika kode golang di compile
- Variable yang dituju tidak bisa disimpan di dalam function


---

# Embed File ke String
## Embed File ke String
- Embed file bisa kita lakukan ke variable dengan tipe data string
- Secara otomatis isi file akan dibaca sebagai text dan masukkan ke variable tersebut

contoh di file :
- [tests\version.txt](tests\version.txt)
- [tests\embed_test.go](tests\embed_test.go)

---

# Embed File ke Byte[]
## Embed File ke Byte[]

- Selain ke tipe data String, embed file juga bisa dilakukan ke variable tipe data []byte
- Ini cocok sekali jika kita ingin melakukan embed file dalam bentuk binary, seperti gambar dan lain-lain


contoh di file :
- [tests\embed_test.go](tests\embed_test.go)
- [tests\terakado_butta.jpg](tests\terakado_butta.jpg)
- [tests\terakado_butta_embed.jpg](tests\terakado_butta_embed.jpg)

---

# Embed Multiple Files
## Embed Multiple Files

- Kadang ada kebutuhan kita ingin melakukan embed beberapa file sekaligus
- Hal ini juga bisa dilakukan menggunakan embed package
- Kita bisa menambahkan komentar //go:embed lebih dari satu baris
- Selain itu variable nya bisa kita gunakan tipe data embed.FS


contoh di file :
- [tests\embed_test.go](tests\embed_test.go)
- [tests\assets\r.txt](tests\assets\r.txt)
- [tests\assets\i.txt](tests\assets\i.txt)
- [tests\assets\o.txt](tests\assets\o.txt)


---

# Path Matcher
## Path Matcher

- Selain manual satu per satu, kita bisa mengguakan path matcher untuk membaca multiple file yang kita inginkan
- Ini sangat cocok ketika misal kita punya pola jenis file yang kita inginkan untuk kita baca
- Caranya, kita perlu menggunakan path matcher seperti pada package function path.Match
- [https://golang.org/pkg/path/#Match](https://golang.org/pkg/path/#Match)


contoh di file :
- [tests\embed_test.go](tests\embed_test.go)
- [tests\assets\r.txt](tests\assets\r.txt)
- [tests\assets\i.txt](tests\assets\i.txt)
- [tests\assets\o.txt](tests\assets\o.txt)
- [tests\assets\a.txt](tests\assets\a.txt)

---

# Hasil Embed di Compile
## Hasil Embed di Compile

- Perlu diketahui, bahwa hasil embed yang dilakukan oleh package embed adalah permanent dan data file yang dibaca disimpan dalam binary file golang nya
- Artinya bukan dilakukan secara realtime membaca file yang ada diluar
- Hal ini menjadikan jika binary file golang sudah di compile, kita tidak butuh lagi file external nya, dan bahkan jika diubah file external nya, isi variable nya tidak akan berubah lagi


## Compile
```bash
go build # untuk compile

.\pzn-belajar-golang-embed.exe # untuk run/execute hasil build
```


contoh di file :
- [main.go](main.go)
- [pzn-belajar-golang-embed.exe](pzn-belajar-golang-embed.exe)
- [terakado_butta_embed_main.jpg](terakado_butta_embed_main.jpg)

---




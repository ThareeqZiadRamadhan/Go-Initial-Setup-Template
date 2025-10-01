package main

import (
	"fmt"
	"github.com/ThareeqZiadRamadhan/Go-Initial-Setup-Template/internal/config"
	"github.com/ThareeqZiadRamadhan/Go-Initial-Setup-Template/internal/config"
)

func main() {
	// Ambil konfigurasi
	cnf := config.GetConfig()

	// Gunakan konfigurasi untuk membuka koneksi DB dan Redis
	connection.GetDBOpenConenction(cnf)
	connection.GetRedisConnection(cnf)

	// Tampilkan pesan
	fmt.Println("Hello world")
}

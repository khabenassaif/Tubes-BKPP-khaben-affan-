package main

import "fmt"

type Pelamar struct {
	Nama         string
	Pendidikan   string
	Pengalaman   int
	Tertulis     float64
	Wawancara    float64
	Keterampilan float64
	NilaiAkhir   float64
	Status       string
}

func main() {
	var jumlah, diterima int
	var skorPend, skorPeng float64
	var lulusTes bool

	fmt.Println("=== SELEKSI PENERIMAAN KARYAWAN BARU ===")
	fmt.Print("Masukkan jumlah pelamar: ")
	fmt.Scan(&jumlah)

	for i := 1; i <= jumlah; i++ {
		var p Pelamar
		fmt.Printf("\n--- Pelamar ke-%d ---\n", i)
		fmt.Print("Nama (1 kata): ")
		fmt.Scan(&p.Nama)
		fmt.Print("Pendidikan (SMA/D3/S1/S2): ")
		fmt.Scan(&p.Pendidikan)
		fmt.Print("Pengalaman Kerja (tahun): ")
		fmt.Scan(&p.Pengalaman)
		fmt.Print("Nilai Tes Tertulis (0-100): ")
		fmt.Scan(&p.Tertulis)
		fmt.Print("Nilai Wawancara (0-100): ")
		fmt.Scan(&p.Wawancara)
		fmt.Print("Nilai Tes Keterampilan (0-100): ")
		fmt.Scan(&p.Keterampilan)

		if p.Pendidikan == "S2" {
			skorPend = 100
		} else if p.Pendidikan == "S1" {
			skorPend = 85
		} else if p.Pendidikan == "D3" {
			skorPend = 70
		} else {
			skorPend = 55
		}

		if p.Pengalaman >= 5 {
			skorPeng = 100
		} else if p.Pengalaman >= 3 {
			skorPeng = 85
		} else if p.Pengalaman >= 1 {
			skorPeng = 70
		} else {
			skorPeng = 50
		}

		p.NilaiAkhir = (skorPend * 0.15) + (skorPeng * 0.15) + (p.Tertulis * 0.25) + (p.Wawancara * 0.20) + (p.Keterampilan * 0.25)
		lulusTes = p.Tertulis >= 60 && p.Wawancara >= 60 && p.Keterampilan >= 60

		if lulusTes && p.NilaiAkhir >= 75 {
			p.Status = "DITERIMA"
			diterima++
		} else {
			p.Status = "TIDAK DITERIMA"
		}

		fmt.Printf("Hasil -> %s | Nilai Akhir: %.2f | Status: %s\n", p.Nama, p.NilaiAkhir, p.Status)
	}

	fmt.Printf("\nTotal Pelamar: %d | Diterima: %d\n", jumlah, diterima)
}

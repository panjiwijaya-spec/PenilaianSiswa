package main

import "fmt"

func main() {
	var nama string
	var tugas, uts, uas float64
	var grade, ulang string
	ulang = "y"

	for ulang == "y" {
		fmt.Print("Masukkan nama: ")
		fmt.Scan(&nama)

		for {
			fmt.Print("Masukkan nilai Tugas (0-100): ")
			fmt.Scan(&tugas)
			if tugas >= 0 && tugas <= 100 {
				break
			}
			fmt.Println("Nilai tidak valid, coba lagi.")
		}

		for {
			fmt.Print("Masukkan nilai UTS (0-100): ")
			fmt.Scan(&uts)
			if uts >= 0 && uts <= 100 {
				break
			}
			fmt.Println("Nilai tidak valid, coba lagi.")
		}

		for {
			fmt.Print("Masukkan nilai UAS (0-100): ")
			fmt.Scan(&uas)
			if uas >= 0 && uas <= 100 {
				break
			}
			fmt.Println("Nilai tidak valid, coba lagi.")
		}

		nilaiAkhir := 0.3*tugas + 0.3*uts + 0.4*uas

		if nilaiAkhir >= 85 {
			grade = "A"
		} else if nilaiAkhir >= 75 {
			grade = "B"
		} else if nilaiAkhir >= 65 {
			grade = "C"
		} else if nilaiAkhir >= 55 {
			grade = "D"
		} else {
			grade = "E"
		}

		fmt.Println("\n=== HASIL PENILAIAN ===")
		fmt.Println("Nama        :", nama)
		fmt.Println("Nilai Tugas :", tugas)
		fmt.Println("Nilai UTS   :", uts)
		fmt.Println("Nilai UAS   :", uas)
		fmt.Println("Nilai Akhir :", nilaiAkhir)
		fmt.Println("Grade       :", grade)

		fmt.Print("\nHitung data lain? (y/n): ")
		fmt.Scan(&ulang)
	}

	fmt.Println("Program selesai.")
}

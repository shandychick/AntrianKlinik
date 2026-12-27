package main
import "fmt"

const MAX int = 9999

type Tanggal struct{
	hari  int
	bulan int
	tahun int
}

type Pasien struct{
	ID string
	nama string
	umur int
	asal string
	tglLahir Tanggal
	tingkatPenyakit int //1. ringan 2. sedang 3. berat
	urutDatang int
}
type tabPasien[MAX]Pasien

func isiAwal(T *tabPasien, n *int, counter *int) {
	T[0] = Pasien{"P01", "Rina_Wulandari", 28, "Yogyakarta", Tanggal{12, 5, 1998}, 1, 1}
	T[1] = Pasien{"P02", "Bambang_Sutrisno", 54, "Sleman", Tanggal{3, 11, 1972}, 3, 2}
	T[2] = Pasien{"P03", "Siti_Nurhaliza", 35, "Gunungkidul", Tanggal{21, 8, 1991}, 2, 3}
	T[3] = Pasien{"P04", "Dimas_Pratama", 19, "Bandung", Tanggal{9, 2, 2007}, 1, 4}
	*n = 4
	*counter = 4
}

func labelTingkat(tingkat int) string {
	var hasil string
	if tingkat == 3 {
		hasil = "berat"
	} else if tingkat == 2 {
		hasil = "sedang"
	} else {
		hasil = "ringan"
	}
	return hasil
}

func tampilMenu() {
	fmt.Println("+====================================================+")
	fmt.Println("|            SISTEM ANTRIAN PASIEN KLINIK            |")
	fmt.Println("+====================================================+")
	fmt.Println("|  1. Tambah Pasien       6. Lihat Antrean Prioritas |")
	fmt.Println("|  2. Ubah Pasien         7. Panggil Pasien          |")
	fmt.Println("|  3. Hapus Pasien        8. Tampil Semua Data       |")
	fmt.Println("|  4. Cari Pasien         0. Keluar                  |")
	fmt.Println("|  5. Urutkan Data                                   |")
	fmt.Println("+====================================================+")
}

func tampil(T tabPasien, n int) {
	var i int
	if n == 0 {
		fmt.Println("Data antrean kosong")
	} else {
		fmt.Println("+-----+------+------------------+------+--------------+------------+---------+---------+")
		fmt.Printf("| %-3s | %-4s | %-16s | %-4s | %-12s | %-10s | %-7s | %-7s |\n",
			"No", "Kode", "Nama", "Umur", "Asal", "Tgl Lahir", "Tingkat", "Datang")
		fmt.Println("+-----+------+------------------+------+--------------+------------+---------+---------+")
		i = 0
		for i < n {
			fmt.Printf("| %-3d | %-4s | %-16s | %-4d | %-12s | %02d-%02d-%04d | %-7s | %-7d |\n",
				i+1, T[i].ID, T[i].nama, T[i].umur, T[i].asal,
				T[i].tglLahir.hari, T[i].tglLahir.bulan, T[i].tglLahir.tahun,
				labelTingkat(T[i].tingkatPenyakit), T[i].urutDatang)
			i = i + 1
		}
		fmt.Println("+-----+------+------------------+------+--------------+------------+---------+---------+")
	}
}

func seqSearchKode(T tabPasien, n int, X string) int {
	var found int = -1
	var j int = 0
	for j < n && found == -1 {
		if T[j].ID == X {
			found = j
		}
		j = j + 1
	}
	return found
}

func seqSearchNama(T tabPasien, n int, X string) int {
	var found int = -1
	var j int = 0
	for j < n && found == -1 {
		if T[j].nama == X {
			found = j
		}
		j = j + 1
	}
	return found
}

func binarySearch(T tabPasien, n int, X string) int {
	var found int = -1
	var med int
	var kr int = 0
	var kn int = n - 1
	for kr <= kn && found == -1 {
		med = (kr + kn) / 2
		if X < T[med].ID {
			kn = med - 1
		} else if X > T[med].ID {
			kr = med + 1
		} else {
			found = med
		}
	}
	return found
}

func selectionSort(T *tabPasien, n int, naik bool) {
	var temp Pasien
	var i, j, idx int
	i = 1
	for i <= n-1 {
		idx = i - 1
		j = i
		for j < n {
			if (naik && T[idx].umur > T[j].umur) || (!naik && T[idx].umur < T[j].umur) {
				idx = j
			}
			j = j + 1
		}
		temp = T[idx]
		T[idx] = T[i-1]
		T[i-1] = temp
		i = i + 1
	}
}

func insertionSort(T *tabPasien, n int, naik bool) {
	var temp Pasien
	var i, j int
	i = 1
	for i <= n-1 {
		j = i
		temp = T[j]
		for j > 0 && ((naik && temp.ID < T[j-1].ID) || (!naik && temp.ID > T[j-1].ID)) {
			T[j] = T[j-1]
			j = j - 1
		}
		T[j] = temp
		i = i + 1
	}
}

func urutPrioritas(T *tabPasien, n int) {
	var temp Pasien
	var i, j int
	var lebihDulu bool
	i = 1
	for i <= n-1 {
		j = i
		temp = T[j]
		lebihDulu = false
		for j > 0 && !lebihDulu {
			if temp.tingkatPenyakit > T[j-1].tingkatPenyakit {
				T[j] = T[j-1]
				j = j - 1
			} else if temp.tingkatPenyakit == T[j-1].tingkatPenyakit && temp.urutDatang < T[j-1].urutDatang {
				T[j] = T[j-1]
				j = j - 1
			} else {
				lebihDulu = true
			}
		}
		T[j] = temp
		i = i + 1
	}
}


func tambah(T *tabPasien, n *int, counter *int) {
	var p Pasien
	var sampah string
	if *n >= MAX {
		fmt.Println("Antrean penuh, kapasitas maksimal", MAX)
	} else {
		fmt.Print("Kode (mis. P05)      : ")
		fmt.Scan(&p.ID)
		if seqSearchKode(*T, *n, p.ID) != -1 {
			fmt.Println("Kode", p.ID, "sudah terdaftar")
		} else {
			fmt.Print("Nama (pakai _)     : ")
			fmt.Scan(&p.nama)
			fmt.Print("Umur               : ")
			fmt.Scan(&p.umur)
			fmt.Print("Asal               : ")
			fmt.Scan(&p.asal)
			fmt.Print("Tgl lahir (h b t)  : ")
			_, errTgl := fmt.Scan(&p.tglLahir.hari, &p.tglLahir.bulan, &p.tglLahir.tahun)
			if errTgl != nil {
				fmt.Scanln(&sampah)
				fmt.Println("Format tanggal tidak valid (hindari awalan 0 seperti 08, pakai 8)")
			}

			p.tingkatPenyakit = 0
			for p.tingkatPenyakit != 1 && p.tingkatPenyakit != 2 && p.tingkatPenyakit != 3 {
				fmt.Print("Tingkat (1/2/3)    : ")
				_, errTingkat := fmt.Scan(&p.tingkatPenyakit)
				if errTingkat != nil {
					fmt.Scanln(&sampah)
					p.tingkatPenyakit = 0
				}
				if p.tingkatPenyakit != 1 && p.tingkatPenyakit != 2 && p.tingkatPenyakit != 3 {
					fmt.Println("Tingkat harus 1 (ringan), 2 (sedang), atau 3 (berat)")
				}
			}

			if p.umur < 0 || p.tglLahir.hari < 1 || p.tglLahir.hari > 31 || p.tglLahir.bulan < 1 || p.tglLahir.bulan > 12 || p.tglLahir.tahun < 1900 {
				fmt.Println("Input umur atau tanggal lahir tidak valid")
			} else {
				*counter = *counter + 1
				p.urutDatang = *counter
				T[*n] = p
				*n = *n + 1
				fmt.Println("Pasien berhasil masuk antrean")
			}
		}
	}
}

func ubah(T *tabPasien, n int) {
	var kode string
	var idx, tingkatBaru int
	fmt.Print("Kode pasien yang diubah : ")
	fmt.Scan(&kode)
	idx = seqSearchKode(*T, n, kode)
	if idx == -1 {
		fmt.Println("Data dengan kode", kode, "tidak ditemukan")
	} else {
		fmt.Print("Nama baru (pakai _)     : ")
		fmt.Scan(&T[idx].nama)
		fmt.Print("Umur baru               : ")
		fmt.Scan(&T[idx].umur)
		fmt.Print("Asal baru               : ")
		fmt.Scan(&T[idx].asal)
		fmt.Print("Tgl lahir baru (h b t)  : ")
		fmt.Scan(&T[idx].tglLahir.hari, &T[idx].tglLahir.bulan, &T[idx].tglLahir.tahun)
		fmt.Print("Tingkat baru (1/2/3)    : ")
		fmt.Scan(&tingkatBaru)
		if tingkatBaru == 1 || tingkatBaru == 2 || tingkatBaru == 3 {
			T[idx].tingkatPenyakit = tingkatBaru
		}
		fmt.Println("Data pasien berhasil diubah")
	}
}

func hapus(T *tabPasien, n *int) {
	var kode string
	var idx, i int
	fmt.Print("Kode pasien yang dihapus : ")
	fmt.Scan(&kode)
	idx = seqSearchKode(*T, *n, kode)
	if idx == -1 {
		fmt.Println("Data dengan kode", kode, "tidak ditemukan")
	} else {
		i = idx
		for i < *n-1 {
			T[i] = T[i+1]
			i = i + 1
		}
		*n = *n - 1
		fmt.Println("Data pasien berhasil dihapus")
	}
}

func cari(T tabPasien, n int) {
	var pilih, idx int
	var kunci string
	var hasil tabPasien
	fmt.Println("1. Sequential Search (kode)")
	fmt.Println("2. Sequential Search (nama)")
	fmt.Println("3. Binary Search (kode terurut)")
	fmt.Print("Pilih : ")
	fmt.Scan(&pilih)
	if pilih == 1 {
		fmt.Print("Kode : ")
		fmt.Scan(&kunci)
		idx = seqSearchKode(T, n, kunci)
	} else if pilih == 2 {
		fmt.Print("Nama (pakai _) : ")
		fmt.Scan(&kunci)
		idx = seqSearchNama(T, n, kunci)
	} else if pilih == 3 {
		fmt.Print("Kode : ")
		fmt.Scan(&kunci)
		insertionSort(&T, n, true)
		idx = binarySearch(T, n, kunci)
	} else {
		fmt.Println("Pilihan tidak valid")
		return
	}

	if idx == -1 {
		fmt.Println("Data pasien tidak ditemukan")
	} else {
		hasil[0] = T[idx]
		tampil(hasil, 1)
	}
}

func urutkan(T *tabPasien, n int) {
	var algo, arah int
	fmt.Println("1. Selection Sort (umur)")
	fmt.Println("2. Insertion Sort (kode)")
	fmt.Print("Pilih : ")
	fmt.Scan(&algo)
	fmt.Println("1. Menaik")
	fmt.Println("2. Menurun")
	fmt.Print("Pilih : ")
	fmt.Scan(&arah)
	if (algo == 1 || algo == 2) && (arah == 1 || arah == 2) {
		if algo == 1 {
			selectionSort(T, n, arah == 1)
		} else {
			insertionSort(T, n, arah == 1)
		}
		fmt.Println("Data berhasil diurutkan")
		tampil(*T, n)
	} else {
		fmt.Println("Pilihan tidak valid")
	}
}

func lihatPrioritas(T tabPasien, n int) {
	var salinan tabPasien
	var i int
	if n == 0 {
		fmt.Println("Antrean kosong")
	} else {
		i = 0
		for i < n {
			salinan[i] = T[i]
			i = i + 1
		}
		urutPrioritas(&salinan, n)
		tampil(salinan, n)
	}
}

func panggilPasien(T *tabPasien, n *int) {
	var salinan tabPasien
	var i, idx int
	if *n == 0 {
		fmt.Println("Tidak ada pasien dalam antrean")
	} else {
		i = 0
		for i < *n {
			salinan[i] = T[i]
			i = i + 1
		}
		urutPrioritas(&salinan, *n)
		fmt.Printf("Memanggil pasien [%s] %s (%s)\n",
			salinan[0].ID, salinan[0].nama, labelTingkat(salinan[0].tingkatPenyakit))
		idx = seqSearchKode(*T, *n, salinan[0].ID)
		if idx != -1 {
			i = idx
			for i < *n-1 {
				T[i] = T[i+1]
				i = i + 1
			}
			*n = *n - 1
		}
	}
}

func main() {
	var T tabPasien
	var n, pilih, counter int
	isiAwal(&T, &n, &counter)
	pilih = -1
	for pilih != 0 {
		fmt.Println()
		tampilMenu()
		fmt.Print("Pilih menu : ")
		fmt.Scan(&pilih)
		fmt.Println()
		if pilih == 1 {
			tambah(&T, &n, &counter)
		} else if pilih == 2 {
			ubah(&T, n)
		} else if pilih == 3 {
			hapus(&T, &n)
		} else if pilih == 4 {
			cari(T, n)
		} else if pilih == 5 {
			urutkan(&T, n)
		} else if pilih == 6 {
			lihatPrioritas(T, n)
		} else if pilih == 7 {
			panggilPasien(&T, &n)
		} else if pilih == 8 {
			tampil(T, n)
		} else if pilih == 0 {
			fmt.Println("Terima kasih.")
		} else {
			fmt.Println("Menu tidak valid")
		}
	}
}
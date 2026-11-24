# Catatan benchmark: throughput SQLite Core (O-08, sebagian)

**Tanggal:** 23 November 2026, ~20:10 WIB
**Lokasi:** VM Muse (AMD EPYC, 1,5 vCPU bersama, disk VM)
**Perintah:** `go test ./internal/store/ -run '^$' -bench . -benchtime 1000x`
**Kode:** `internal/store/throughput_test.go` (diukur pada DB berkas mode WAL,
bukan `:memory:`, agar mewakili deployment).

## Hasil

| Operasi | ns/op | Setara |
|---------|-------|--------|
| CreateTask | 86.739 | ±11.500 task/detik |
| AddCostRecord | 78.451 | ±12.700 catatan/detik |
| SearchMemories (FTS5, 1.000 memori, top-5) | 2.580.002 | ±2,6 ms/query, ±388 query/detik |

## Penilaian

Jalur tulis SQLite **bukan bottleneck untuk v0.1**: pemakaian satu pengguna
adalah hitungan task per menit, sementara Core mampu belasan ribu tulis per
detik. Pencarian memori FTS5 2,6 ms pada 1.000 memori juga masih jauh di bawah
ambang yang terasa pengguna.

Yang belum diukur (sisa O-08): ambang skala sqlite-vec — sqlite-vec adalah
bagian FR-014 (retrieval dokumen) yang ditunda ke v0.2, jadi pengukurannya
ikut pindah ke v0.2. Bila memori tumbuh jauh melampaui ribuan entri, ukur ulang
SearchMemories pada 10.000+ memori sebelum memutuskan perlu/tidaknya indeks vektor.

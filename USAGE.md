# Panduan Pemakaian PRD-FELINO

## 1. Persyaratan

- Go 1.27 atau lebih baru.
- Koneksi internet.
- API key OpenRouter.

## 2. Instalasi

```
git clone <repo>
cd prd-felino
go mod tidy
```

## 3. Konfigurasi

Salin contoh env:

```
cp .env.example .env
```

Isi nilai:

```
OPENROUTER_API_KEY=sk-or-...
OPENROUTER_MODEL=openai/gpt-4o-mini
OPENROUTER_BASE_URL=https://openrouter.ai/api/v1
```

API key tidak boleh dibagikan atau dicatat di log.

## 4. Menjalankan

```
go run ./cmd/prd-felino
```

Atau build binary:

```
go build -o felino ./cmd/prd-felino
./prd-felino
```

## 5. Perintah CLI

- `/help` tampilkan bantuan.
- `/prd [path]` baca PRD Markdown dan buat task.
- `/tasks` tampilkan daftar task.
- `/run` atau `/next` kerjakan task berikutnya.
- `/status` tampilkan progres.
- `/model [nama]` lihat atau ganti model.
- `/exit` keluar.

## 6. Alur Kerja

1. Jalankan `/prd` untuk membaca `prd.md`.
2. Jalankan `/tasks` untuk melihat daftar task.
3. Jalankan `/run` untuk mengerjakan task berikutnya.
4. AI memberi rencana dan perubahan file.
5. Tinjau perubahan, lalu setujui dengan `y`.
6. Setujui command yang disarankan bila perlu.
7. Progres disimpan otomatis.

## 7. Persetujuan Keamanan

- Perubahan file ditampilkan sebelum diterapkan.
- Command shell memerlukan persetujuan.
- Operasi file dibatasi pada workspace.
- Hapus file memerlukan persetujuan.

## 8. Melanjutkan Progres

Progres disimpan di `.prd-felino/progress.json` dan task di `.prd-felino/tasks.json`. Setelah aplikasi ditutup, jalankan lagi dan gunakan `/run` untuk melanjutkan.

## 9. Catatan

- Jika tidak ada API key, mode terbatas tanpa AI.
- Model dapat diganti tanpa mengubah source code.
- Gunakan `/model` untuk daftar model.

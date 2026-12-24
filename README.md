# PRD-FELINO

AI coding agent berbasis PRD. CLI menggunakan Go.

## Menjalankan

```
go run ./cmd/prd-felino
```

## Konfigurasi

Salin `.env.example` ke `.env` dan isi `OPENROUTER_API_KEY`.

## Perintah

- `/prd` baca PRD
- `/tasks` daftar task
- `/run` kerjakan task berikutnya
- `/status` progres
- `/model` pilih model
- `/exit` keluar

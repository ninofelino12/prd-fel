PRD: PRD-FELINO

Versi: 1.0
Status: Ready for Development
Bahasa: Go (Golang)
AI Provider: OpenRouter
Platform: Linux, Chromebook Linux, Termux
Interface: CLI
Storage: JSON + Markdown

1. Tujuan

PRD-FELINO adalah AI coding agent sederhana yang mampu membaca PRD, membagi pekerjaan menjadi task, mengimplementasikan kode, menjalankan pengujian, dan menyimpan progres.

Prinsip utama: ringan, modular, sederhana, dan mudah dikembangkan.

2. Teknologi

- Go
- Cobra CLI
- OpenRouter API menggunakan net/http
- godotenv
- encoding/json
- Markdown parser
- os/exec untuk command execution

Tidak menggunakan database server.

3. Fitur Utama

3.1 AI Engine

- Koneksi OpenRouter.
- API key melalui ".env".
- Pemilihan model.
- Streaming respons.
- System prompt khusus coding agent.
- Penanganan API error dan timeout.

3.2 PRD Manager

- Membaca file PRD Markdown.
- Mengidentifikasi checklist.
- Mengubah checklist menjadi task.
- Menyimpan task ke JSON.
- Menandai task selesai atau gagal.

3.3 Agent Runner

Siklus kerja:

1. Memilih task.
2. Membaca instruksi PRD.
3. Memeriksa struktur proyek.
4. Menganalisis kebutuhan.
5. Membuat rencana implementasi.
6. Menghasilkan perubahan kode.
7. Meminta persetujuan pengguna.
8. Menerapkan perubahan.
9. Menjalankan test.
10. Menyimpan progres.

3.4 Workspace Manager

- Membaca file.
- Membuat file.
- Mengubah file.
- Melihat struktur direktori.
- Membatasi operasi pada workspace.
- Menampilkan perubahan sebelum diterapkan.

3.5 Command Executor

- Menjalankan build.
- Menjalankan test.
- Menjalankan command proyek.
- Meminta persetujuan sebelum eksekusi.
- Menampilkan output dan error.

3.6 Progress Manager

Menyimpan:

- Task selesai.
- Task tertunda.
- Task gagal.
- Riwayat pekerjaan.
- File yang diubah.
- Waktu pengerjaan.

4. CLI Commands

Command| Fungsi
"felino"| Membuka CLI
"/prd"| Membaca PRD
"/tasks"| Melihat daftar task
"/run"| Mengerjakan task berikutnya
"/next"| Melanjutkan pekerjaan
"/status"| Melihat progres
"/model"| Memilih model
"/help"| Bantuan
"/exit"| Keluar

5. Struktur Direktori

prd-felino/
├── cmd/
│   └── felino/
│       └── main.go
├── internal/
│   ├── ai/
│   │   └── openrouter.go
│   ├── agent/
│   │   ├── runner.go
│   │   └── prompt.go
│   ├── prd/
│   │   ├── parser.go
│   │   └── tasks.go
│   ├── workspace/
│   │   └── files.go
│   ├── executor/
│   │   └── command.go
│   └── session/
│       └── progress.go
├── .prd-felino/
│   └── progress.json
├── prd.md
├── .env
├── .env.example
├── go.mod
└── README.md

6. Konfigurasi

OPENROUTER_API_KEY=
OPENROUTER_MODEL=
OPENROUTER_BASE_URL=https://openrouter.ai/api/v1

Model dapat diganti tanpa mengubah source code.

7. Format Task

{
  "id": 1,
  "title": "Initialize project",
  "description": "Create initial project structure",
  "status": "pending",
  "dependencies": [],
  "files": [],
  "result": ""
}

Status:

- pending
- in_progress
- completed
- failed

8. Aturan Keamanan

- API key tidak boleh ditampilkan dalam log.
- Operasi file dibatasi pada workspace.
- Tidak boleh mengeksekusi shell command tanpa persetujuan.
- Perubahan file harus dapat ditinjau.
- Jangan menghapus file tanpa persetujuan.
- Simpan progres setelah setiap task.

9. Tahapan Development

Phase 1: Foundation

- Inisialisasi Go project.
- Cobra CLI.
- Konfigurasi ENV.
- OpenRouter connection.

Phase 2: PRD

- Markdown parser.
- Task manager.
- Progress JSON.

Phase 3: Agent

- Agent runner.
- Prompt builder.
- Context reader.
- Task execution loop.

Phase 4: Workspace

- File reader.
- File writer.
- Change preview.
- Command executor.

Phase 5: Integration

- Integrasi semua modul.
- Error handling.
- Build dan test.
- Dokumentasi.

10. Batasan MVP

Tidak termasuk:

- MCP.
- Multi-agent.
- Plugin manager.
- Vector database.
- RAG.
- Browser automation.
- Dashboard web.
- Multi-provider AI.

11. Kriteria Selesai

PRD-FELINO dinyatakan berhasil apabila:

1. Dapat terkoneksi dengan OpenRouter.
2. Dapat membaca PRD Markdown.
3. Dapat menghasilkan daftar task.
4. Dapat menjalankan task secara bertahap.
5. Dapat membaca dan mengubah file proyek.
6. Dapat menjalankan build dan test dengan persetujuan.
7. Dapat menyimpan dan melanjutkan progres setelah aplikasi ditutup.

Target akhir: satu binary Go yang ringan dan siap digunakan sebagai AI coding assistant berbasis PRD.

## Tasks

- [ ] Inisialisasi Go project dan Cobra CLI
- [ ] Implementasi konfigurasi ENV dan OpenRouter connection
- [ ] Implementasi PRD Markdown parser
- [ ] Implementasi Task manager dan Progress JSON
- [ ] Implementasi Agent runner dan Prompt builder
- [ ] Implementasi Workspace manager
- [ ] Implementasi Command executor
- [ ] Integrasi semua modul dan error handling
- [ ] Build dan test
- [ ] Dokumentasi

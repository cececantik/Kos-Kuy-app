# koskuy - Aplikasi Buat Atur Duit

Ini adalah aplikasi buat ngatur keuangan yang dibuat pake Go, dengan database PostgreSQL.

## Cara Menjalankan Aplikasi (Super Gampang!)

Proyek ini sudah dikemas dengan Docker. Kamu cuma butuh **Docker** dan **Docker Compose** ter-install di komputermu.

1.  **Clone atau Download Proyek Ini**

2.  **Jalankan Perintah Ini**

    Buka terminal di folder proyek, lalu jalankan:

    ```bash
    docker-compose up --build
    ```

    Perintah ini akan melakukan semua hal ini secara otomatis:
    *   Menyiapkan dan menjalankan database PostgreSQL.
    *   Membangun dan menjalankan aplikasi Go.

    Aplikasi akan bisa diakses di `http://localhost:8080`.

## Ngetes API

Aplikasi ini nyediain REST API lengkap buat ngatur transaksi keuangan. Kamu bisa ngetes API-nya pake Postman.

### Endpoint API

#### Autentikasi
- `POST /api/auth/register` - Daftar user baru
- `POST /api/auth/login` - Login dan dapet token JWT

#### Kategori
- `POST /api/kategori/` - Bikin kategori baru
- `GET /api/kategori/` - Liat semua kategori
- `PUT /api/kategori/:id` - Update kategori
- `DELETE /api/kategori/:id` - Hapus kategori

#### Transaksi
- `POST /api/transaksi/` - Bikin transaksi baru
- `GET /api/transaksi/` - Liat semua transaksi
- `PUT /api/transaksi/:id` - Update transaksi
- `DELETE /api/transaksi/:id` - Hapus transaksi

#### Laporan
- `GET /api/laporan/ringkas` - Liat laporan ringkas
- `GET /api/laporan/bulanan?bulan=X&tahun=YYYY` - Liat laporan bulanan

### Ngetes pake Postman

Buat panduan lengkap ngetes API pake Postman, termasuk file koleksi Postman yang udah siap pake, liat aja file [POSTMAN_GUIDE.md](POSTMAN_GUIDE.md) di direktori ini.

Cara import koleksinya:
1.  Buka Postman
2.  Klik "Import" dan pilih file `koskuy_postman_collection.json`
3.  Atur environment-nya dengan base URL `http://localhost:8080`
4.  Ikutin urutan ngetesnya (Daftar -> Login -> Endpoint lainnya)
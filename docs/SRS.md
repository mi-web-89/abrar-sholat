# Software Requirements Specification (SRS) — Abrar Sholat API

| Field | Keterangan |
|---|---|
| Versi | 1.0 |
| Tanggal | 31 Desember 2026 |
| Referensi | `docs/PRD.md` v0.2 |
| Cakupan | Backend API MVP |

## 1. Pendahuluan

### 1.1 Tujuan

Dokumen ini menerjemahkan PRD menjadi spesifikasi teknis yang dapat diimplementasikan dan diuji: kontrak API, aturan bisnis, model data, integrasi eksternal, dan kebutuhan non-fungsional.

### 1.2 Ruang Lingkup

Backend API untuk orang tua: autentikasi, lokasi jadwal sholat, profil anak, jadwal sholat (equran.id), pencatatan sholat 5 waktu + qada, poin & badge otomatis, riwayat & ringkasan monitoring.

### 1.3 Definisi Istilah

| Istilah | Arti |
|---|---|
| Orang tua | Pemilik akun (user dengan role `user`); satu-satunya aktor API |
| Anak | Profil anak milik satu orang tua; tidak punya akun |
| Catatan sholat | Status satu waktu sholat untuk satu anak pada satu tanggal |
| Qada | Mengganti sholat yang terlewat |
| Badge | Reward otomatis pada ambang total poin |
| Jendela koreksi | Hari ini s.d. 7 hari ke belakang berdasarkan zona waktu lokasi |
| Hari ini | Tanggal saat ini di zona waktu lokasi orang tua |

### 1.4 Referensi

- `docs/PRD.md` v0.2 (disetujui)
- Starter kit: Go, Fiber v3, GORM, PostgreSQL, JWT, `pkg/clients`, `pkg/utils/pagination`

## 2. Deskripsi Umum

### 2.1 Arsitektur

- API REST JSON di bawah `/api/v1`, arsitektur mengikuti starter (`api/routes.go`, `api/handlers`, `api/middlewares`, `modules/*`, `db/models`).
- Database PostgreSQL; migrasi memakai AutoMigrate yang sudah ada.
- Autentikasi JWT Bearer (middleware `JWTAuth` + `VerifyToken`).
- Integrasi eksternal: equran.id (publik, HTTP JSON) melalui `pkg/clients`; jadwal di-cache di database.
- Tanpa job scheduler: seluruh perhitungan poin/badge berjalan sinkron saat transaksi tulis.

### 2.2 Aktor & Hak Akses

| Aktor | Hak akses |
|---|---|
| Publik | Register, login |
| Orang tua (JWT) | Profil, lokasi jadwal, CRUD anak miliknya, jadwal, catatan sholat, riwayat, ringkasan |
| Anak | Tidak ada akses (tidak punya akun) |
| Admin | Tidak ada fitur admin di MVP |

Aturan kepemilikan: semua data anak dan turunannya hanya dapat diakses pemiliknya; data milik akun lain **dianggap tidak ditemukan (404)**.

### 2.3 Batasan MVP

Tidak termasuk: notifikasi, berbagi anak antar-akun, fitur admin, reward manual, analitik tren, multi-lokasi per anak, pemindahan tanggal catatan, pemulihan data hapus lunak, purge otomatis.

## 3. Konvensi API

### 3.1 Format Umum

- Base path: `/api/v1`
- Request/response: `application/json` (kecuali endpoint starter yang multipart)
- Autentikasi: header `Authorization: Bearer <token>`
- Format tanggal: `YYYY-MM-DD`; jam jadwal: `HH:mm`; timestamp: RFC3339
- ID: integer
- Envelope respons (mengikuti starter):
  - Sukses: `{"status":"success","message":"...","data": ...}`
  - Gagal: `{"status":"failed","message":"..."}` (opsional `data` untuk detail validasi)

### 3.2 Nilai Enum (case-sensitive, lowercase)

| Field | Nilai |
|---|---|
| `prayer` | `subuh`, `dzuhur`, `ashar`, `maghrib`, `isya` |
| `status` | `tepat_waktu`, `terlambat`, `tidak_sholat` |
| `reason` | `sakit`, `safar` |
| `qada_status` | `belum`, `sudah` |
| `gender` | `laki_laki`, `perempuan` |
| `badge.code` | `rajin`, `konsisten`, `istikamah` |

### 3.3 Status HTTP

| Kode | Penggunaan |
|---|---|
| 200 | Sukses baca/ubah/hapus |
| 201 | Sukses buat (register, anak, catatan) |
| 400 | Body/query tidak valid secara format |
| 401 | Token tidak valid/kedaluwarsa |
| 404 | Sumber daya tidak ditemukan atau milik akun lain |
| 409 | Duplikat catatan (anak+tanggal+waktu) / username-email |
| 422 | Validasi field gagal atau aturan bisnis dilanggar |
| 429 | Rate limit |
| 503 | Layanan equran.id tidak tersedia |

Rate limit memakai middleware yang ada: login 5/menit; `GET /profile` 50/menit; endpoint lain default 100/menit per IP + method + path.

## 4. Kebutuhan Fungsional & Kontrak API

### 4.1 Autentikasi & Profil (sudah ada, dipertahankan)

- `POST /api/v1/auth/register` — field `username`, `email`, `password`, `address`; field wilayah administratif starter (`province_id`, `city_id`, `district_id`) dihapus; user baru role `user`; lokasi jadwal belum diisi (null).
- `POST /api/v1/auth/login` — mengembalikan token JWT (string) di `data`.
- `GET /api/v1/profile` — respons user ditambah field `prayer_province` dan `prayer_city` (nullable).
- `PATCH /api/v1/profile/edit` — tetap multipart seperti starter; tidak mengubah lokasi jadwal.

### 4.2 Lokasi Jadwal Sholat

| Method & Path | Auth | Deskripsi |
|---|---|---|
| `GET /api/v1/prayer-locations/provinces` | JWT | Daftar nama provinsi dari equran.id |
| `GET /api/v1/prayer-locations/cities?province={nama}` | JWT | Daftar kabupaten/kota untuk provinsi tersebut |
| `PUT /api/v1/profile/prayer-location` | JWT | Menetapkan/mengubah lokasi jadwal akun |

**`PUT /profile/prayer-location` request:**

```json
{ "province": "Jawa Barat", "city": "Kota Bogor" }
```

**Response data:**

```json
{ "province": "Jawa Barat", "city": "Kota Bogor", "timezone": "Asia/Jakarta" }
```

Aturan:

- `province` dan `city` wajib; harus ada di daftar equran.id (validasi nama persis).
- Satu lokasi per akun; `PUT` mengganti lokasi lama.
- Bila equran.id gagal diakses untuk validasi → 503.
- `province`/`city` tidak valid → 422.
- Perubahan lokasi tidak mengubah catatan yang sudah ada.

### 4.3 Profil Anak

| Method & Path | Deskripsi |
|---|---|
| `POST /api/v1/children` | Tambah anak |
| `GET /api/v1/children` | Daftar anak milik akun |
| `GET /api/v1/children/{childId}` | Detail anak |
| `PATCH /api/v1/children/{childId}` | Ubah data anak (partial) |
| `DELETE /api/v1/children/{childId}` | Hapus lunak anak |

**Request POST/PATCH:** `name` (string, wajib saat create, 1–100 karakter setelah trim), `birth_date` (`YYYY-MM-DD`, wajib saat create, tidak boleh di masa depan), `gender` (`laki_laki`/`perempuan`, wajib saat create). PATCH minimal satu field.

**Response data (objek anak):**

```json
{
  "id": 1,
  "name": "Ahmad",
  "birth_date": "2018-05-10",
  "gender": "laki_laki",
  "age": 8,
  "total_points": 125,
  "badges": [
    { "code": "rajin", "name": "Rajin", "awarded_at": "2026-12-20T03:00:00Z" }
  ],
  "created_at": "2026-12-01T03:00:00Z",
  "updated_at": "2026-12-01T03:00:00Z"
}
```

Aturan:

- Semua usia diizinkan; `age` dihitung saat baca (tahun penuh) berdasarkan "hari ini" di zona waktu lokasi (fallback `Asia/Jakarta` bila lokasi belum diatur).
- `GET /children` mengembalikan array objek anak (hanya yang belum dihapus).
- `DELETE` melakukan soft delete (`deleted_at`); anak dan seluruh data turunannya tidak dapat diakses lagi; pemulihan tidak tersedia.
- Anak/childId milik akun lain atau sudah dihapus → 404.

### 4.4 Jadwal Sholat

| Method & Path | Deskripsi |
|---|---|
| `GET /api/v1/prayer-schedules?date=YYYY-MM-DD` | Jadwal 5 waktu untuk lokasi akun pada tanggal diminta (default: hari ini) |

**Response data:**

```json
{
  "date": "2026-12-31",
  "province": "Jawa Barat",
  "city": "Kota Bogor",
  "timezone": "Asia/Jakarta",
  "times": {
    "subuh": "04:19",
    "dzuhur": "12:00",
    "ashar": "15:26",
    "maghrib": "18:19",
    "isya": "19:30"
  }
}
```

Aturan:

- Lokasi akun belum diatur → 422 `prayer location is not set`.
- `date` hanya boleh dalam rentang `hari ini - 7` s.d. `hari ini` (zona waktu lokasi); di luar itu → 422.
- Data diambil dari cache; bila belum ada, ambil bulan terkait dari equran.id lalu simpan cache.
- equran.id gagal dan cache tidak tersedia → 503 `prayer schedule unavailable`.

### 4.5 Pencatatan Sholat & Qada

| Method & Path | Deskripsi |
|---|---|
| `POST /api/v1/children/{childId}/prayer-records` | Buat catatan |
| `PATCH /api/v1/children/{childId}/prayer-records/{recordId}` | Ubah catatan (status/alasan/qada) |
| `DELETE /api/v1/children/{childId}/prayer-records/{recordId}` | Hapus catatan (hard delete) |
| `GET /api/v1/children/{childId}/prayer-records` | Riwayat catatan |

**POST request:**

```json
{
  "date": "2026-12-31",
  "prayer": "subuh",
  "status": "tidak_sholat",
  "reason": "sakit",
  "qada_status": "belum",
  "qada_date": null
}
```

Aturan create:

- `date`, `prayer`, `status` wajib.
- `date` harus dalam jendela koreksi `[hari ini - 7, hari ini]` (zona waktu lokasi; fallback `Asia/Jakarta` bila lokasi belum diatur); masa depan → 422.
- Untuk `status = tidak_sholat`: `reason` wajib (`sakit`/`safar`); `qada_status` opsional default `belum`; jika `qada_status = sudah`, `qada_date` wajib dan harus `>= date` serta `<= hari ini`; jika `belum`, `qada_date` harus null/absen.
- Untuk status selain `tidak_sholat`: `reason`, `qada_status`, `qada_date` harus absen/null (jika dikirim → 422).
- Jika `date = hari ini`, sholat belum dimulai menurut jadwal equran.id → 422. Jika `date < hari ini`, validasi waktu mulai otomatis terpenuhi. Jika jadwal tidak tersedia (equran gagal & cache kosong) → validasi waktu mulai dilewati (fallback).
- Duplikat `(anak, tanggal, waktu sholat)` → 409 `prayer record already exists`.

**PATCH request (minimal satu field):** `status`, `reason`, `qada_status`, `qada_date` (parsial). `date`/`prayer`/anak tidak dapat diubah.

- Catatan harus berada dalam jendela koreksi; di luar jendela → 422.
- State akhir harus memenuhi invariants:
  - `tidak_sholat`: `reason` wajib; `qada_status` `belum`/`sudah`; `sudah` wajib `qada_date` (rentang `date`..`hari ini`); `belum` → `qada_date` null.
  - Selain `tidak_sholat`: `reason`, `qada_status`, `qada_date` otomatis null; mengirim field tersebut bersama status non-`tidak_sholat` → 422.
  - Jika status berubah dari non-`tidak_sholat` ke `tidak_sholat` tanpa `reason` → 422.
- `qada_status` `sudah` → `belum` menghapus `qada_date` dan memicu hitung ulang poin (poin qada -3).
- **DELETE** hanya untuk catatan dalam jendela koreksi; di luar itu → 422; penghapusan memicu hitung ulang poin.

**Response record (POST/PATCH dan item GET):**

```json
{
  "id": 12,
  "child_id": 1,
  "date": "2026-12-31",
  "prayer": "subuh",
  "status": "tepat_waktu",
  "reason": null,
  "qada_status": null,
  "qada_date": null,
  "points": 10,
  "created_at": "2026-12-31T04:30:00Z",
  "updated_at": "2026-12-31T04:30:00Z"
}
```

- `points`: 10 (`tepat_waktu`), 5 (`terlambat`), 3 (`tidak_sholat` + `sudah`), 0 lainnya.

**GET riwayat — query:** `from` (opsional), `to` (opsional), `prayer` (opsional), `status` (opsional), `page` (default 1), `limit` (default 20, maks 100). Bila `from` dan `to` diberikan, `from <= to`. Urutan: `date DESC`, lalu urutan waktu `subuh, dzuhur, ashar, maghrib, isya`.

Response data: `{"items":[...], "pagination":{"page":1,"limit":20,"total_rows":..,"total_pages":..}}`.

### 4.6 Monitoring — Ringkasan

`GET /api/v1/children/{childId}/summary?from=YYYY-MM-DD&to=YYYY-MM-DD`

- `from`, `to` wajib; `from <= to`; rentang maksimal 366 hari (lebih → 422).
- Response data:

```json
{
  "child_id": 1,
  "from": "2026-12-01",
  "to": "2026-12-31",
  "counts": { "tepat_waktu": 20, "terlambat": 5, "tidak_sholat": 3 },
  "points_in_period": 230,
  "total_points": 260,
  "badges": [
    { "code": "rajin", "name": "Rajin", "awarded_at": "2026-12-20T03:00:00Z" }
  ]
}
```

- `counts`: jumlah catatan per status dalam rentang (hanya catatan yang ada; "belum dicatat" tidak dihitung — A17).
- `points_in_period`: jumlah poin dari catatan yang tanggalnya dalam rentang (nilai poin dihitung dari state catatan saat ini).
- `total_points`: total poin sepanjang waktu (state terkini).
- `badges`: semua badge yang sudah diraih (sepanjang waktu).

## 5. Aturan Bisnis & Perhitungan

### 5.1 Zona Waktu & Jendela Koreksi

- Peta provinsi equran.id → zona waktu:
  - `Asia/Jakarta` (WIB): Aceh, Sumatera Utara, Sumatera Barat, Riau, Kepulauan Riau, Jambi, Bengkulu, Sumatera Selatan, Kepulauan Bangka Belitung, Lampung, DKI Jakarta, Jawa Barat, Banten, Jawa Tengah, D.I. Yogyakarta, Jawa Timur, Kalimantan Barat, Kalimantan Tengah.
  - `Asia/Makassar` (WITA): Bali, Nusa Tenggara Barat, Nusa Tenggara Timur, Kalimantan Selatan, Kalimantan Timur, Kalimantan Utara, Sulawesi Utara, Gorontalo, Sulawesi Tengah, Sulawesi Barat, Sulawesi Selatan, Sulawesi Tenggara.
  - `Asia/Jayapura` (WIT): Maluku, Maluku Utara, Papua, Papua Barat.
- Bila lokasi akun belum diatur → "hari ini" memakai `Asia/Jakarta` (keputusan SRS turunan A15/A23).
- Jendela koreksi: `[today - 7 hari, today]` inklusif.

### 5.2 Poin

| Kondisi catatan | Poin |
|---|---|
| `tepat_waktu` | 10 |
| `terlambat` | 5 |
| `tidak_sholat` + `qada_status = sudah` | 3 |
| lainnya | 0 |

Total poin anak = jumlah poin seluruh catatan anak saat ini (dihitung, tidak disimpan sebagai saldo terpisah).

### 5.3 Badge

| Kode | Nama | Ambang total poin |
|---|---|---|
| `rajin` | Rajin | 100 |
| `konsisten` | Konsisten | 300 |
| `istikamah` | Istikamah | 600 |

- Badge dicatat di `child_badges` sekali per `(child_id, code)`; `awarded_at` diisi saat pertama kali tercapai.
- Badge **tidak pernah dicabut** saat poin turun karena koreksi/hapus.

### 5.4 Transaksi Tulis Catatan (Create/Update/Delete)

Dalam satu transaksi database:

1. Kunci baris anak (`SELECT ... FOR UPDATE`) untuk serialisasi penulisan per anak.
2. Validasi aturan bisnis dan simpan perubahan catatan.
3. Hitung ulang total poin dari seluruh catatan anak.
4. Untuk setiap ambang badge yang belum dimiliki anak, jika `total_poin >= ambang` → insert `child_badges` (tangani unique conflict sebagai no-op).
5. Commit.

Kegagalan di langkah mana pun → rollback.

### 5.5 Integrasi equran.id

- Base URL: `https://equran.id/api/v2/shalat` (dapat dikonfigurasi via env `EQURAN_BASE_URL`, default nilai tersebut).
- Endpoint:
  - Jadwal: `GET {base}/shalat?provinsi={nama}&kabkota={nama}&bulan={1-12}&tahun={YYYY}`
  - Provinsi: `GET {base}/provinsi`
  - Kabkota: `GET {base}/kabkota?provinsi={nama}`
- Timeout HTTP 5 detik; request memakai `context`; tidak ada retry otomatis di MVP.
- Respons sukses dianggap valid bila HTTP 200, `code == 200`, dan `data.jadwal` berisi data; field yang dipakai: `tanggal` + `subuh`, `dzuhur`, `ashar`, `maghrib`, `isya` (`HH:mm`). Field lain (`imsak`, `terbit`, `dhuha`, `tanggal_lengkap`, `hari`) diabaikan.
- Cache: tabel `prayer_schedule_days` per `(province, city, date)`. Bila tanggal yang diminta belum ada di cache → ambil satu bulan penuh ke equran.id lalu simpan seluruh hari bulan itu. Cache tidak kedaluwarsa di MVP.
- Kegagalan (timeout, non-200, `code != 200`, payload tidak valid):
  - Endpoint jadwal → 503 bila cache tidak punya data tanggal tersebut.
  - Validasi waktu mulai saat pencatatan → jika cache/equran tidak tersedia, validasi dilewati (pencatatan tetap diizinkan); endpoint riwayat/summary tidak bergantung pada equran.
  - Endpoint provinsi/kabkota/lokasi → 503.

### 5.6 Hapus Anak & Isolasi Data

- Hapus anak = set `children.deleted_at`; catatan dan badge tetap tersimpan, tetapi seluruh endpoint anak/riwayat/summary menolak dengan 404.
- Tidak ada restore/purge di MVP; retensi tanpa batas waktu.
- Semua query data anak wajib memfilter `children.user_id = <user dari token>` dan `children.deleted_at IS NULL`.

## 6. Model Data

### 6.1 Perubahan `users` (tabel starter)

| Kolom | Tipe | Keterangan |
|---|---|---|
| `prayer_province` | varchar(100) null | Nama provinsi equran.id |
| `prayer_city` | varchar(100) null | Nama kabkota equran.id |

Kolom wilayah administratif starter `province_id`, `city_id`, dan `district_id` dihapus dari tabel `users` melalui migrasi drop kolom eksplisit.

### 6.2 Tabel `children`

| Kolom | Tipe | Constraint |
|---|---|---|
| `id` | bigint PK | |
| `user_id` | bigint | NOT NULL, FK users(id), index |
| `name` | varchar(100) | NOT NULL |
| `birth_date` | date | NOT NULL |
| `gender` | varchar(16) | NOT NULL, CHECK in (`laki_laki`,`perempuan`) |
| `created_at`, `updated_at` | timestamptz | NOT NULL |
| `deleted_at` | timestamptz | NULL, index |

### 6.3 Tabel `prayer_records`

| Kolom | Tipe | Constraint |
|---|---|---|
| `id` | bigint PK | |
| `child_id` | bigint | NOT NULL, FK children(id), index |
| `date` | date | NOT NULL |
| `prayer` | varchar(16) | NOT NULL, CHECK in 5 waktu |
| `status` | varchar(16) | NOT NULL, CHECK in 3 status |
| `reason` | varchar(16) | NULL, CHECK in (`sakit`,`safar`) |
| `qada_status` | varchar(16) | NULL, CHECK in (`belum`,`sudah`) |
| `qada_date` | date | NULL |
| `created_at`, `updated_at` | timestamptz | NOT NULL |

Constraint:

- UNIQUE `(child_id, date, prayer)`
- INDEX `(child_id, date)`
- CHECK konsistensi: `status = 'tidak_sholat'` → `reason` dan `qada_status` NOT NULL; `status <> 'tidak_sholat'` → `reason`, `qada_status`, `qada_date` NULL; `qada_status = 'sudah'` → `qada_date` NOT NULL; `qada_status = 'belum'` → `qada_date` NULL.

### 6.4 Tabel `child_badges`

| Kolom | Tipe | Constraint |
|---|---|---|
| `id` | bigint PK | |
| `child_id` | bigint | NOT NULL, FK children(id), index |
| `code` | varchar(16) | NOT NULL, CHECK in (`rajin`,`konsisten`,`istikamah`) |
| `awarded_at` | timestamptz | NOT NULL |

Constraint: UNIQUE `(child_id, code)`.

### 6.5 Tabel `prayer_schedule_days` (cache internal)

| Kolom | Tipe | Constraint |
|---|---|---|
| `id` | bigint PK | |
| `province` | varchar(100) | NOT NULL |
| `city` | varchar(100) | NOT NULL |
| `date` | date | NOT NULL |
| `subuh`, `dzuhur`, `ashar`, `maghrib`, `isya` | time | NOT NULL |
| `fetched_at` | timestamptz | NOT NULL |

Constraint: UNIQUE `(province, city, date)`.

## 7. Kebutuhan Non-Fungsional

| ID | Kategori | Requirement |
|---|---|---|
| NFR-01 | Keamanan | Semua endpoint baru wajib JWT; kepemilikan diverifikasi di setiap query; data akun lain → 404 |
| NFR-02 | Privasi | Data pribadi anak (nama, tanggal lahir, jenis kelamin) tidak ditulis ke log aplikasi |
| NFR-03 | Performa | Endpoint non-eksternal target p95 ≤ 500 ms pada beban MVP; query memakai index; riwayat dipaginasi (maks 100) |
| NFR-04 | Reliabilitas | Transaksi + row lock untuk penulisan catatan; unique constraint mencegah duplikasi; timeout equran 5 detik |
| NFR-05 | Ketersediaan | Kegagalan equran tidak memblokir pencatatan (fallback A21); endpoint jadwal mengembalikan 503 yang jelas |
| NFR-06 | Observabilitas | Log terstruktur (zap) untuk error; tanpa PII; request log & rate limit existing dipertahankan |
| NFR-07 | Maintainability | Modul terpisah mengikuti pola starter (mis. `modules/children`, `modules/schedule`, `modules/prayer`); konstanta enum terpusat |
| NFR-08 | Pengujian | Unit test aturan poin/badge, jendela 7 hari, validasi waktu mulai, fallback, qada, isolasi kepemilikan, timezone; `go test ./...` lulus |
| NFR-09 | Konfigurasi | `EQURAN_BASE_URL` opsional (default `https://equran.id/api/v2/shalat`); env lain tetap seperti starter |
| NFR-10 | Kompatibilitas | Respons endpoint starter dipertahankan, kecuali field `province_id`, `city_id`, `district_id` dihapus; user response mendapat field lokasi tambahan |

## 8. Matriks Error Utama

| Kondisi | HTTP | Pesan |
|---|---|---|
| Body JSON tidak valid / tipe salah | 400 | `invalid request body` |
| Token tidak valid/kedaluwarsa | 401 | mengikuti starter |
| Anak/catatan bukan milik akun atau tidak ada | 404 | `child not found` / `prayer record not found` |
| Catatan duplikat | 409 | `prayer record already exists` |
| Tanggal di masa depan / di luar jendela 7 hari | 422 | `date is outside the allowed correction window` |
| Waktu sholat belum dimulai | 422 | `prayer time has not started` |
| `reason` kosong untuk `tidak_sholat` | 422 | `reason is required when status is tidak_sholat` |
| `qada_date` di luar rentang | 422 | `invalid qada date` |
| Lokasi belum diatur | 422 | `prayer location is not set` |
| Provinsi/kabkota tidak ditemukan | 422 | `invalid province` / `invalid city` |
| equran.id gagal tanpa cache | 503 | `prayer schedule unavailable` |
| Rate limit terlampaui | 429 | `too many requests, please try again later` |

## 9. Acceptance Criteria Utama

1. **Kepemilikan:** akun A tidak dapat melihat/mengubah anak atau catatan akun B (404).
2. **Jendela koreksi:** catatan untuk `today` dan `today-7` diterima; `today-8` dan besok ditolak (422), dihitung dengan zona waktu lokasi.
3. **Validasi waktu mulai:** mencatat sholat hari ini sebelum jam jadwal ditolak bila jadwal tersedia; saat equran gagal & cache kosong, pencatatan tetap berhasil.
4. **Poin:** `tepat_waktu`=10, `terlambat`=5, qada selesai=3, lainnya 0; total poin mencerminkan koreksi/hapus catatan.
5. **Qada:** `belum`→`sudah` butuh tanggal qada valid; kembali ke `belum` menghapus poin 3; perubahan tanggal qada tidak menambah poin lagi.
6. **Badge:** mencapai total 100/300/600 memberi badge masing-masing sekali; koreksi yang menurunkan poin tidak mencabut badge; tidak ada badge ganda.
7. **Duplikasi:** membuat dua catatan untuk anak+tanggal+waktu yang sama → 409.
8. **Soft delete:** setelah anak dihapus, seluruh endpoint anak/riwayat/summary mengembalikan 404; data lain tidak terpengaruh.
9. **Ringkasan:** `counts`, `points_in_period`, `total_points`, dan `badges` sesuai data; unrecorded tidak dihitung sebagai `tidak_sholat`.
10. **Locale/waktu:** perhitungan "hari ini" dan validasi waktu sholat mengikuti zona waktu provinsi lokasi (WIB/WITA/WIT).

## 10. Keputusan Desain SRS

1. Nilai enum wire memakai bahasa Indonesia lowercase (`tepat_waktu`, `tidak_sholat`, `laki_laki`, dst.).
2. Tanpa lokasi jadwal, "hari ini" memakai `Asia/Jakarta` agar jendela koreksi tetap bisa dihitung.
3. Ringkasan periode dibatasi maksimal 366 hari; riwayat default 20 item, maksimal 100 per halaman.
4. `qada_date` harus `>= date` dan `<= hari ini`.
5. Lokasi diubah lewat `PUT /api/v1/profile/prayer-location`; daftar wilayah diproksikan lewat endpoint `/api/v1/prayer-locations/*`.
6. Cache jadwal tidak kedaluwarsa di MVP; timeout equran 5 detik.

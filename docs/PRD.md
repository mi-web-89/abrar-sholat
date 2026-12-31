# Product Requirements Document (PRD) — Abrar Sholat API

| Field | Keterangan |
|---|---|
| Versi | 0.2 (Asumsi & ketergantungan terkonfirmasi) |
| Tanggal | 31 Desember 2026 |
| Status | Disetujui — menjadi baseline untuk SRS |
| Cakupan | Backend API (MVP) |

## 1. Ringkasan Produk

Abrar Sholat adalah backend API untuk aplikasi pendamping sholat anak. Aplikasi dipakai **orang tua** untuk mencatat status sholat lima waktu anak, memantau riwayat dan ringkasan perkembangannya, serta memberi motivasi melalui poin dan badge otomatis. Jadwal sholat diambil dari **equran.id**. Anak usia 7–12 tahun adalah fokus utama, tetapi tidak memiliki akun dan tidak berinteraksi langsung dengan API.

## 2. Latar Belakang & Masalah

**Pernyataan masalah:** Orang tua membutuhkan cara terstruktur untuk membantu anak belajar sholat lima waktu dan memantau perkembangannya secara konsisten.

**Pain points orang tua:**

- Pencatatan masih manual/ad hoc sehingga mudah lupa dan tidak konsisten.
- Tidak ada riwayat yang dapat dievaluasi untuk melihat perkembangan anak.
- Reward diberikan spontan tanpa dasar, sulit dievaluasi.
- Tidak tahu jadwal sholat yang akurat untuk wilayahnya.
- Pencatatan bergantung penuh pada orang tua karena anak bukan pengguna sistem.

**Catatan positioning:** Masalah utama produk adalah *pembinaan dan pemantauan*, bukan sekadar jadwal sholat.

## 3. Tujuan Produk & Metrik Keberhasilan

| Tujuan | Deskripsi |
|---|---|
| G1 | Memudahkan orang tua mencatat aktivitas sholat anak secara rutin dan cepat |
| G2 | Memberi gambaran perkembangan anak melalui riwayat dan ringkasan |
| G3 | Memberi motivasi kepada anak melalui reward otomatis yang konsisten |
| G4 | Menyediakan jadwal sholat akurat sesuai lokasi sebagai acuan pencatatan |

**Metrik keberhasilan** *(angka target ditetapkan setelah baseline pasca-rilis)*:

| Jenis | Metrik | Definisi |
|---|---|---|
| Utama | Konsistensi pencatatan | Rata-rata jumlah hari per minggu per anak aktif yang memiliki minimal 1 catatan sholat |
| Pendukung | Aktivasi | Persentase orang tua yang menambahkan ≥1 anak dalam 7 hari setelah daftar |
| Pendukung | Kelengkapan | Rata-rata jumlah waktu sholat tercatat per minggu per anak aktif (maks. 35) |
| Pendukung | Retensi | Persentase orang tua yang masih mencatat di minggu ke-4 |
| Pendukung | Pencapaian reward | Persentase anak aktif yang memperoleh minimal satu badge |

## 4. Pengguna & Stakeholder

| Peran | Keterangan |
|---|---|
| Pengguna utama | Orang tua/wali pemilik akun; satu akun dapat memiliki banyak anak; satu anak hanya milik satu akun |
| Penerima manfaat (bukan pengguna) | Anak usia 7–12 tahun (fokus utama; usia lain diizinkan) |
| Stakeholder | Pemilik produk/developer, penyedia eksternal equran.id |

## 5. Ruang Lingkup MVP

**Termasuk MVP:**

1. Autentikasi orang tua (register, login, profil) — memakai modul starter.
2. Pengaturan satu lokasi jadwal sholat per akun.
3. Manajemen profil anak (tambah, lihat, ubah, hapus lunak).
4. Jadwal sholat dari equran.id (dengan cache dan fallback).
5. Pencatatan status sholat 5 waktu + qada (buat, ubah, hapus).
6. Poin dan badge otomatis.
7. Riwayat dan ringkasan monitoring per anak.

**Tidak termasuk MVP:**

login anak, berbagi anak antar akun, fitur admin, notifikasi/pengingat, reward manual, analitik tren, multi-lokasi per anak, pemindahan tanggal catatan, pemulihan data hapus lunak.

## 6. Asumsi & Ketergantungan

**Asumsi (terkonfirmasi pada 31 Desember 2026):**

| ID | Asumsi |
|---|---|
| A5 | Alasan `tidak sholat` hanya `sakit` dan `safar` |
| A6 | Tanggal qada diisi manual dan tidak lebih awal dari tanggal sholat |
| A7 | Qada hanya keterangan tambahan; status tetap `tidak sholat` (termasuk di ringkasan) |
| A8 | Poin berlaku per satu waktu sholat |
| A10 | Badge dihitung dari total poin kumulatif sepanjang waktu |
| A12 | Ambang/nama badge: 100 "Rajin", 300 "Konsisten", 600 "Istikamah" |
| A13 | Perubahan qada mengikuti jendela koreksi 7 hari |
| A15 | "Hari ini" mengikuti zona waktu lokasi yang dipilih orang tua |
| A17 | Sholat tanpa catatan berstatus "belum dicatat": 0 poin, bukan `tidak sholat`, tidak diisi otomatis |
| A23 | Lokasi jadwal boleh diatur setelah registrasi; tanpa lokasi, jadwal tidak tersedia dan pencatatan memakai fallback |
| A24 | Data anak yang dihapus lunak tidak dipulihkan lewat API di MVP |

**Ketergantungan:**

- API equran.id (publik, sudah diverifikasi):
  - Jadwal: `GET https://equran.id/api/v2/shalat?provinsi=<nama>&kabkota=<nama>&bulan=<1-12>&tahun=<tahun>`
  - Daftar provinsi: `GET https://equran.id/api/v2/shalat/provinsi`
  - Daftar kabupaten/kota: `GET https://equran.id/api/v2/shalat/kabkota?provinsi=<nama>`
  - Respons jadwal memuat `subuh`, `dzuhur`, `ashar`, `maghrib`, `isya` (ditambah `imsak`, `terbit`, `dhuha`); lokasi memakai nama provinsi dan kabkota, bukan ID angka.
- Starter kit: autentikasi JWT, PostgreSQL/GORM, middleware validasi, rate limiting.

## 7. Alur Pengguna Utama

1. **Onboarding:** daftar → login → atur lokasi jadwal → tambah anak.
2. **Pencatatan:** pilih anak, tanggal, waktu sholat → sistem validasi tanggal & waktu mulai → pilih status → bila `tidak sholat` pilih alasan, qada default `belum` → poin/badge dihitung otomatis.
3. **Koreksi:** dalam 7 hari, ubah status/alasan/qada atau hapus catatan → poin dihitung ulang; badge tetap.
4. **Qada:** tandai `belum` → `sudah` + tanggal qada (+3 poin sekali); dapat dikembalikan ke `belum` dalam jendela koreksi.
5. **Monitoring:** lihat riwayat kronologis dan ringkasan periode per anak.
6. **Jadwal:** sistem mengambil jadwal equran.id dan menyimpannya di cache.

## 8. Business Requirements (BR)

| ID | Requirement |
|---|---|
| BR-01 | Orang tua dapat mencatat aktivitas sholat anak 5 waktu dengan cepat dan konsisten |
| BR-02 | Orang tua memperoleh gambaran perkembangan sholat anak (riwayat + ringkasan) |
| BR-03 | Anak memperoleh motivasi melalui reward otomatis (poin, badge) yang adil dan konsisten |
| BR-04 | Jadwal sholat akurat sesuai lokasi orang tua |
| BR-05 | Data anak hanya dapat diakses oleh akun orang tuanya |

## 9. Functional Requirements (FR)

Semua FR berprioritas **Must** untuk MVP.

**Autentikasi & akun**

| ID | Requirement |
|---|---|
| FR-AUTH-01 | Orang tua dapat register dan login memakai mekanisme JWT yang ada |
| FR-AUTH-02 | Semua endpoint selain register/login wajib autentikasi |
| FR-AUTH-03 | Orang tua dapat menetapkan satu lokasi jadwal sholat per akun (nama provinsi + kabkota equran.id) dan mengubahnya |

**Profil anak**

| ID | Requirement |
|---|---|
| FR-CHILD-01 | Tambah anak: nama, tanggal lahir, jenis kelamin; semua usia diizinkan; respons menyertakan umur |
| FR-CHILD-02 | Lihat daftar dan detail anak milik sendiri |
| FR-CHILD-03 | Ubah profil anak milik sendiri |
| FR-CHILD-04 | Hapus anak secara lunak: anak beserta catatan, poin, dan badge-nya tidak dapat diakses lagi |

**Jadwal sholat**

| ID | Requirement |
|---|---|
| FR-SCHED-01 | Menyediakan jadwal 5 waktu dari equran.id untuk lokasi akun |
| FR-SCHED-02 | Jadwal mencakup minimal hari ini dan tanggal dalam jendela koreksi 7 hari |
| FR-SCHED-03 | Jadwal di-cache; bila equran.id gagal dan cache kosong, pencatatan tetap diizinkan tanpa validasi waktu mulai |

**Pencatatan**

| ID | Requirement |
|---|---|
| FR-REC-01 | Buat catatan unik per anak × tanggal × waktu sholat dengan status `tepat waktu`, `terlambat`, atau `tidak sholat` |
| FR-REC-02 | Status `tidak sholat` wajib alasan `sakit`/`safar`; qada default `belum` |
| FR-REC-03 | Validasi tanggal: tidak di masa depan, tidak lebih dari 7 hari ke belakang; setelah waktu sholat dimulai bila jadwal tersedia |
| FR-REC-04 | Ubah catatan dalam jendela 7 hari (status, alasan, qada); tanggal catatan tidak dapat dipindahkan |
| FR-REC-05 | Ubah qada `belum` → `sudah` wajib tanggal qada (≥ tanggal sholat) dan memberi +3 poin sekali |
| FR-REC-06 | Qada `sudah` dapat dikembalikan ke `belum` dalam jendela koreksi; poin dihitung ulang |
| FR-REC-07 | Catatan dapat dihapus dalam jendela koreksi; poin dihitung ulang |

**Reward**

| ID | Requirement |
|---|---|
| FR-REW-01 | Poin otomatis: tepat waktu 10, terlambat 5, qada selesai 3, lainnya 0 |
| FR-REW-02 | Total poin adalah akumulasi sepanjang waktu dari catatan terkini |
| FR-REW-03 | Badge otomatis sekali per ambang saat total poin mencapai 100/300/600 |
| FR-REW-04 | Koreksi/penghapusan menghitung ulang poin; badge yang sudah diperoleh tidak dicabut |

**Monitoring**

| ID | Requirement |
|---|---|
| FR-MON-01 | Riwayat kronologis per anak dengan filter rentang tanggal |
| FR-MON-02 | Ringkasan periode: jumlah per status, total poin, badge yang diraih |
| FR-MON-03 | Semua data hanya dapat diakses pemilik; data akun lain dianggap tidak ditemukan |

## 10. Aturan Bisnis

**Poin**

| Kejadian | Poin |
|---|---|
| Sholat `tepat waktu` | +10 |
| Sholat `terlambat` | +5 |
| Qada ditandai `sudah` (dari `belum`) | +3 (sekali) |
| `tidak sholat` belum qada / belum dicatat | 0 |

**Badge:** total poin kumulatif 100 → "Rajin", 300 → "Konsisten", 600 → "Istikamah". Masing-masing diberikan sekali per anak dan tidak dicabut saat koreksi.

**Jendela koreksi:** hari ini sampai 7 hari ke belakang (zona waktu lokasi). Tanggal masa depan ditolak. Validasi "waktu mulai" hanya berlaku bila jadwal tersedia.

## 11. Technical Requirements & Constraints (TR)

| ID | Requirement |
|---|---|
| TR-01 | Stack starter: Go, Fiber v3, GORM, PostgreSQL; ikuti pola modul, handler, middleware, dan migrasi yang ada |
| TR-02 | Autentikasi memakai JWT starter; anak tidak punya akun |
| TR-03 | Semua query anak/catatan dibatasi pemilik dari token; data orang lain → 404 |
| TR-04 | Integrasi equran.id melalui `pkg/clients` dengan timeout dan `context`; cache jadwal di database |
| TR-05 | Lokasi jadwal disimpan sebagai nama provinsi dan kabkota equran.id pada akun; field wilayah administratif starter (`province_id`/`city_id`/`district_id`) dihapus dan tidak dipakai untuk jadwal |
| TR-06 | "Hari ini" mengikuti zona waktu lokasi akun |
| TR-07 | Constraint unik `(anak, tanggal, waktu sholat)` dan `(anak, kode badge)`; perhitungan poin/badge dalam transaksi saat penulisan |
| TR-08 | Format error mengikuti starter (400/401/403/404/409/422); pakai rate limiter yang ada |
| TR-09 | Data pribadi anak tidak ditulis ke log |
| TR-10 | Perhitungan reward sinkron saat penulisan; tanpa job scheduler di MVP |
| TR-11 | Pemisahan modul mengikuti struktur `modules/*`; pengujian aturan poin, jendela 7 hari, validasi waktu, isolasi kepemilikan; verifikasi `gofmt`, `go build`, `go vet`, `go test` |

## 12. Model Data Konseptual & Kapabilitas API

**Entitas utama:** `User` (orang tua; starter + lokasi jadwal berupa nama provinsi & kabkota equran.id), `Child` (milik satu user; soft delete), `PrayerRecord` (anak, tanggal, waktu sholat, status, alasan, status/tanggal qada), `ChildBadge` (anak, kode badge, waktu raih), cache `PrayerSchedule`. **Poin dihitung dari catatan terkini** (tidak disimpan terpisah di MVP).

**Kapabilitas API (kontrak rinci di SRS):** autentikasi; profil & lokasi; CRUD anak; jadwal sholat; pencatatan (buat/ubah/hapus/qada); riwayat & ringkasan monitoring. Semua di bawah `/api/v1`.

## 13. Risiko & Mitigasi

| Risiko | Mitigasi |
|---|---|
| Endpoint equran.id tidak tersedia/berubah | Verifikasi dokumentasi sebelum implementasi; cache; fallback pencatatan tanpa validasi waktu |
| Perubahan bentuk respons/parameter equran.id | Isolasi pemanggilan di adapter klien; kontrak API diuji; cache dan fallback pencatatan |
| Data tidak akurat karena input manual | Validasi jendela 7 hari, validasi waktu mulai, hitung ulang transaksional |
| Kebocoran data anak | Isolasi kepemilikan di setiap query, tanpa log data pribadi |
| Scope reward melebar | Batasi pada poin + 3 badge; tanpa streak/level |
| Zona waktu ambigu | Kunci A15 dan uji batas hari |

## 14. Tindak Lanjut untuk SRS

Semua pertanyaan produk dan ketergantungan eksternal sudah dikonfirmasi. Sisa pekerjaan sebelum implementasi:

1. Kontrak endpoint rinci, format payload, dan kode error.

**Keputusan yang sudah diambil:**

- Asumsi Bagian 6 terkonfirmasi (31 Desember 2026).
- Lokasi jadwal disimpan sebagai nama provinsi + kabkota equran.id; field wilayah starter tidak dipakai untuk jadwal.
- Data yang dihapus lunak disimpan tanpa batas waktu di MVP (tanpa purge otomatis).
- Angka target metrik ditetapkan setelah baseline pasca-rilis.

## 15. Definisi Selesai MVP

- Seluruh FR Must berfungsi dan memiliki acceptance criteria yang lulus di SRS/pengujian.
- Aturan poin, badge, qada, dan jendela koreksi teruji otomatis.
- Isolasi data antar-akun terverifikasi.
- Seluruh verifikasi `gofmt`, `go build`, `go vet`, `go test` lulus.

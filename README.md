# Sandbox_MenuWarung

Aplikasi CLI (*Command Line Interface*) berbasis **Go** untuk mengelola data menu warung — kategori, menu, dan tag menu — menggunakan **GORM** sebagai ORM dan **MySQL** sebagai database.

Proyek ini dibuat sebagai bahan praktikum untuk mempelajari **arsitektur berlapis (*layered architecture*)** pada Go: `model` → `repository` → `service` → `main`.

## Daftar Isi

- [Teknologi yang Digunakan](#teknologi-yang-digunakan)
- [Cara Clone dan Menjalankan](#cara-clone-dan-menjalankan)
- [Struktur Proyek](#struktur-proyek)
- [Arsitektur Berlapis](#arsitektur-berlapis)
- [Model Data](#model-data)
- [Operasi CRUD](#operasi-crud)
- [Alur Program](#alur-program)
- [Troubleshooting](#troubleshooting)

## Teknologi yang Digunakan

| Komponen | Teknologi |
|---|---|
| Bahasa pemrograman | Go (versi pada `go.mod`) |
| ORM | [GORM](https://gorm.io) (`gorm.io/gorm`) |
| Driver database | `gorm.io/driver/mysql` (`github.com/go-sql-driver/mysql`) |
| Database | MySQL (lokal, port `3306`) |
| Nama database | `warung_db_gorm` |
| Nama modul Go | `menu_cli` |

## Cara Clone dan Menjalankan

### Prasyarat

Sebelum menjalankan aplikasi, pastikan perangkat sudah terinstal:

1. **Go** — sesuaikan dengan versi di `go.mod`, lalu periksa dengan:

   ```bash
   go version
   ```

2. **MySQL Server** yang sedang berjalan di `127.0.0.1:3306` (misalnya dari XAMPP, MySQL Installer, atau Docker).

3. **Git** — untuk mengambil kode dari repositori.

### 1. Clone repositori

```bash
git clone https://github.com/darizkipratama/Sandbox_MenuWarung.git
cd Sandbox_MenuWarung
```

### 2. Buat database MySQL

Aplikasi menggunakan `AutoMigrate` untuk membuat **tabel**, tetapi **database** harus dibuat terlebih dahulu. Buat database `warung_db_gorm` melalui terminal MySQL:

```sql
CREATE DATABASE warung_db_gorm;
```

Atau melalui satu perintah dari terminal / PowerShell:

```bash
mysql -u root -e "CREATE DATABASE IF NOT EXISTS warung_db_gorm;"
```

> **Catatan:** secara default aplikasi terhubung sebagai user `root` **tanpa password** (lihat DSN pada `main.go`). Jika MySQL di perangkat Anda menggunakan password atau port yang berbeda, sesuaikan baris berikut di `main.go`:
>
> ```go
> dsn := "root:@tcp(127.0.0.1:3306)/warung_db_gorm?charset=utf8mb4&parseTime=True&loc=Local"
> ```

### 3. Unduh dependensi

```bash
go mod tidy
go mod download
```

### 4. Jalankan aplikasi

```bash
go run .
```

Jika berhasil, program akan:

1. Terhubung ke MySQL.
2. Membuat tabel secara otomatis melalui `AutoMigrate` (tabel `kategoris`, `menu_warungs`, `tag_menus`, dan `menu_tag`).
3. Mengisi data contoh: kategori *Makanan* dan *Minuman*, menu *Nasi Goreng* dan *Es Teh Manis*, serta tag *Best Seller* dan *Most Viral*.
4. Menampilkan data kategori beserta menu-menu terkait, dan data menu beserta kategori dan tag-nya menggunakan `Preload`.

Untuk menjalankan ulang dari awal (data bersih), hapus isi tabel atau jatuhkan (*drop*) database `warung_db_gorm`, lalu buat ulang dan jalankan kembali program.

## Struktur Proyek

Struktur folder mengikuti pola arsitektur berlapis yang dijelaskan pada slide presentasi:

```
Sandbox_MenuWarung/
├── main.go                  # Titik masuk program (composition root):
│                            # koneksi DB, AutoMigrate, wiring layer,
│                            # pengisian data contoh, dan demo query relasi
├── go.mod                   # Modul Go: menu_cli
├── go.sum                   # Checksum dependensi
├── model/                   # Definisi struct dan relasi antar entitas
│   ├── kategori.go          #   Kategori
│   ├── menu.go              #   MenuWarung
│   └── tagmenu.go           #   TagMenu
├── repository/              # Akses data ke database (satu-satunya layer
│   ├── kategori.go          #   yang memakai GORM): CRUD + GetFiltered
│   ├── menu.go              #
│   └── tagmenu.go           #
└── service/                 # Logika bisnis: interface repository dan
    ├── kategori.go          #   service sebagai perantara antara main
    ├── menu.go              #   dan repository
    └── tagmenu.go           #
```

Setiap entitas (Kategori, MenuWarung, TagMenu) mengikuti **pola file yang sama** di ketiga layer — satu file model, satu file repository, dan satu file service — sehingga menambah entitas baru cukup dengan mengikuti pola tersebut.

## Arsitektur Berlapis

```mermaid
flowchart TD
    Main["main.go<br/>Composition Root<br/>(wiring + data contoh)"] --> Service["service/<br/>Logika bisnis<br/>(interface)"]
    Service --> RepoInt["Interface Repository<br/>didefinisikan di service"]
    RepoInt -. diimplementasikan oleh .-> Repo["repository/<br/>Akses data (GORM)"]
    Repo --> DB[("MySQL<br/>warung_db_gorm")]
    Model["model/<br/>Struct + tag GORM"] -. dipakai semua layer .-> Main
    Model -.-> Service
    Model -.-> Repo
```

Arah dependensi selalu satu arah ke bawah:

| Layer | Tanggung jawab | Boleh memakai |
|---|---|---|
| `main.go` | Menghubungkan semua layer (*composition root*), membuka koneksi DB, mengisi data contoh | `model`, `repository`, `service`, GORM |
| `service/` | Menyediakan operasi bisnis melalui **interface** repository. Saat ini masih berupa delegasi tipis (*pass-through*); aturan bisnis — misalnya validasi harga — ditambahkan di sini | Interface yang didefinisikan sendiri, `model` |
| `repository/` | Satu-satunya layer yang menulis query GORM ke MySQL: CRUD, filter, pencarian, dan pagination | `model`, GORM |
| `model/` | Mendeskripsikan bentuk data dan relasinya melalui struct dan tag GORM. Tidak berisi logika | — |

Contoh *wiring* di `main.go` (constructor injection):

```go
kategoriService := service.NewKategoriService(repository.NewKategoriRepository(db))
menuService     := service.NewMenuWarungService(repository.NewMenuWarungRepository(db))
tagMenuService  := service.NewTagMenuService(repository.NewTagMenuRepository(db))
```

Karena `service` hanya bergantung pada **interface** (`KategoriRepository`, `MenuWarungRepository`, `TagMenuRepository`), repository asli dapat diganti dengan *mock* saat pengujian — tanpa perlu database sungguhan.

## Model Data

Terdapat tiga entitas utama dengan dua jenis relasi:

```mermaid
erDiagram
    KATEGORI ||--o{ MENU_WARUNG : "memiliki banyak"
    MENU_WARUNG }o--o{ TAG_MENU : "many-to-many via menu_tag"
    KATEGORI {
        int ID
        string Nama
    }
    MENU_WARUNG {
        int ID
        string Nama
        decimal Harga
        bool Ketersediaan
        int KategoriID
    }
    TAG_MENU {
        int ID
        string Nama
    }
```

### 1. Kategori — tabel `kategoris`

Mewakili kelompok menu, misalnya *Makanan* dan *Minuman*.

| Kolom | Tipe | Keterangan |
|---|---|---|
| `ID` | `int` | *Primary key*, auto increment |
| `Nama` | `varchar(100)` | Tidak boleh kosong (*not null*) |

Relasi: **satu kategori memiliki banyak menu** (`Kategori` 1:N `MenuWarung`) melalui field `MenuWarungForeignKey` dengan tag `gorm:"foreignKey:KategoriID"`.

### 2. MenuWarung — tabel `menu_warungs`

Mewakili satu item menu yang dijual warung.

| Kolom | Tipe | Keterangan |
|---|---|---|
| `ID` | `int` | *Primary key*, auto increment |
| `Nama` | `varchar(100)` | Tidak boleh kosong, misalnya *Nasi Goreng* |
| `Harga` | `decimal(10,2)` | Tidak boleh kosong, misalnya `15000` |
| `Ketersediaan` | `bool` | Status tersedia / habis (*not null*) |
| `KategoriID` | `int` | *Foreign key* ke tabel `kategoris` (*not null*) |

Relasi:

- **Satu menu termasuk dalam satu kategori** melalui `KategoriID` dan field `KategoriForeignKey`.
- **Satu menu memiliki banyak tag, dan satu tag dapat dipakai banyak menu** (*many-to-many*) melalui tabel penghubung `menu_tag` (tag `gorm:"many2many:menu_tag;"`).

### 3. TagMenu — tabel `tag_menus`

Mewakili label pada menu, misalnya *Best Seller* dan *Most Viral*.

| Kolom | Tipe | Keterangan |
|---|---|---|
| `ID` | `int` | *Primary key*, auto increment |
| `Nama` | `varchar(100)` | Tidak boleh kosong (*not null*) |

Relasi: **many-to-many dengan MenuWarung** melalui tabel penghubung `menu_tag` yang sama.

### Tabel penghubung `menu_tag`

Dibuat otomatis oleh GORM (`AutoMigrate`) untuk relasi many-to-many antara `menu_warungs` dan `tag_menus`. Pada `main.go`, hubungan ini diisi dengan:

```go
db.Model(&menuWarungVariable1).Association("TagMenuForeignKey").Append(&tagMenuVariable1)
db.Model(&menuWarungVariable2).Association("TagMenuForeignKey").Append(&tagMenuVariable1, &tagMenuVariable2)
```

## Operasi CRUD

Setiap repository dan service menyediakan operasi yang sama untuk entitasnya:

| Operasi | Fungsi | Keterangan |
|---|---|---|
| Tambah | `Create(data)` | Menyimpan data baru; `ID` terisi otomatis oleh GORM |
| Ambil semua | `GetAll()` | Mengambil seluruh data tanpa filter |
| Ambil satu | `GetByID(id)` | Mengambil satu data berdasarkan ID |
| Ambil terfilter | `GetFiltered(filter)` | Pencarian berdasarkan nama, filter lain, dan pagination |
| Ubah | `Update(id, data)` | Memperbarui kolom tertentu saja (dengan `Select(...)`) |
| Hapus | `Delete(id)` | Menghapus data; error `ErrRecordNotFound` jika ID tidak ada |

Struct filter yang tersedia:

- **`KategoriFilter`** dan **`TagMenuFilter`**: `Nama`, `Page`, `PageSize`
- **`MenuWarungFilter`**: `Nama`, `Ketersediaan` (`*bool`), `KategoriID` (`*int`), `MinHarga` dan `MaxHarga` (`*float64`), `Page`, `PageSize`

Field bertipe pointer (`*bool`, `*int`, `*float64`) membedakan *"tidak diisi"* (`nil`, filter dilewati) dari nilai asli seperti `false` atau `0`. Pagination dihitung dengan:

```go
query = query.Offset((page - 1) * filter.PageSize).Limit(filter.PageSize)
```

Semua error dari repository dibungkus dengan `fmt.Errorf("...: %w", err)` agar konteks operasi tetap terbaca tanpa menghilangkan error aslinya.

## Alur Program

```mermaid
sequenceDiagram
    participant M as main.go
    participant S as service
    participant R as repository
    participant G as GORM
    participant DB as MySQL
    M->>G: AutoMigrate (buat tabel)
    M->>M: Wiring repository → service
    M->>S: Create(kategori / menu / tag)
    S->>R: Create(data)
    R->>G: db.Create(data)
    G->>DB: INSERT ...
    DB-->>M: ID terisi pada struct
    M->>G: Association().Append(tag) — isi tabel menu_tag
    M->>G: Preload relasi → First(...) — tampilkan data
```

## Troubleshooting

| Gejala | Penyebab umum | Solusi |
|---|---|---|
| `Error 1049: Unknown database 'warung_db_gorm'` | Database belum dibuat | Jalankan `CREATE DATABASE warung_db_gorm;` |
| `dial tcp 127.0.0.1:3306: connectex: No connection` | MySQL belum berjalan / port salah | Jalankan MySQL server, periksa port pada DSN di `main.go` |
| `Error 1045: Access denied for user 'root'` | Password MySQL tidak sesuai DSN | Sesuaikan user/password pada DSN di `main.go` |
| `go.mod requires go >= ...` | Versi Go lebih lama dari `go.mod` | Perbarui Go ke versi yang tercantum di `go.mod` |
| Data contoh terduplikasi setiap kali dijalankan | `main.go` selalu melakukan *seed* data | Kosongkan tabel sebelum menjalankan ulang jika tidak ingin duplikat |

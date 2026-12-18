# Stamps Mini Test

Terima kasih sudah meluangkan waktu mengoreksi mini test saya. Kedua tugas dikerjakan dengan Go, masing-masing di folder sendiri:

- `1-foobar/` — mencetak angka 100 turun ke 1 tanpa bilangan prima, dengan aturan Foo/Bar/FooBar.
- `2-weather/` — prakiraan cuaca Jakarta lima hari dari OpenWeatherMap, satu suhu per hari (ambil data terdekat dengan jam 12 siang waktu Jakarta).

## Cara Menjalankan

Butuh Go terpasang; cek dengan `go version`.

**Tugas 1:**

```bash
cd 1-foobar
go run main.go
```

**Tugas 2:**

Key API gratis dari [OpenWeatherMap](https://home.openweathermap.org/api_keys). Key dibaca lewat environment variable, tidak ditulis di source code.

```bash
cd 2-weather
export OPENWEATHER_API_KEY=key_anda
go run main.go
```

Di Windows PowerShell, ganti baris export dengan:

```powershell
$env:OPENWEATHER_API_KEY = "key_anda"
```

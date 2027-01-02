# Micro

Editor terminal modern, penerus nano. Satu binary statis tanpa dependency. Kunci inti: `Ctrl-s` save, `Ctrl-q` quit, `Ctrl-g` help.

---

## Buka, Simpan, Keluar

```bash
micro FILE              # buka file
micro +10:3 FILE        # buka di baris 10, kolom 3
micro +/regex FILE      # buka lalu cari regex
micro -options          # daftar semua opsi konfigurasi
micro -version          # versi
micro -config-dir DIR   # pakai folder config lain
```

```text
Ctrl-s     # save
Ctrl-q     # quit
Ctrl-g     # help in-editor (menu bantuan)
Ctrl-o     # buka file
```

---

## Command Mode & Pencarian

```text
Ctrl-e     # command bar (ketik perintah: set, save, quit, open, ...)
Ctrl-l     # goto baris (command-edit: goto)
Ctrl-f     # find
Alt-f      # find literal (tanpa regex)
Ctrl-n     # match berikutnya
Ctrl-p     # match sebelumnya
Ctrl-b     # shell mode (jalankan perintah shell, output ke buffer)
```

---

## Edit Dasar

```text
Ctrl-z     # undo
Ctrl-y     # redo
Ctrl-c     # copy (seleksi) / copy baris
Ctrl-x     # cut (seleksi) / cut baris
Ctrl-k     # cut seluruh baris
Ctrl-v     # paste
Ctrl-d     # duplicate seleksi / baris
Ctrl-a     # select all
Ctrl-t     # tab baru (indent di dalam seleksi)
Tab        # autocomplete / indent / insert tab
Backspace  # hapus 1 char (Ctrl-h sama)
Alt-Backspace / Alt-Ctrl-h  # hapus word ke kiri
Delete     # hapus char di kanan kursor
Enter      # baris baru
Ctrl-w     # split (NextSplit|FirstSplit)
```

---

## Gerakan & Seleksi

```text
↑ ↓ ← →            # kursor
Ctrl-← / Ctrl-→    # word kiri / kanan
Alt-f / Alt-b      # word kanan / kiri (gaya Emacs)
Home / End         # awal / akhir baris (toggle)
Ctrl-Home / Ctrl-End  # awal / akhir file
PageUp / PageDown  # halaman atas / bawah
Ctrl-Up / Ctrl-Down   # awal / akhir file
Alt-{ / Alt-}      # paragraf sebelumnya / berikutnya
Alt-↑ / Alt-↓      # pindah baris ke atas / bawah
```

**Seleksi:** tahan `Shift` + panah / `Shift-Home` / `Shift-End` / `Ctrl-Shift-←→` (per word) / `Ctrl-Shift-Home-End` (ke awal/akhir file) / `Shift-PageUp-Down`. `Esc` = deselect.

---

## Tab

```text
Ctrl-t         # tab baru
Alt-,          # tab sebelumnya
Alt-.          # tab berikutnya
Ctrl-PageUp    # tab sebelumnya
Ctrl-PageDown  # tab berikutnya
```

---

## Macro & Multi-cursor

```text
Ctrl-u         # mulai/berhenti rekam macro
Ctrl-j         # putar macro
Alt-n          # spawn multi-cursor (di match berikutnya)
Alt-m          # spawn multi-cursor dari seleksi
Alt-Shift-↑    # tambah cursor ke baris atas
Alt-Shift-↓    # tambah cursor ke baris bawah
Alt-p          # hapus cursor terakhir
Alt-c          # hapus semua multi-cursor
Alt-x          # skip match (lewati cursor berikutnya)
```

---

## Lain-lain

```text
Insert     # toggle overwrite mode
Ctrl-r     # toggle ruler (garis kolom)
Alt-g      # toggle menu keybinding (keymenu)
Esc        # deselect / clear info / tutup
F2         # save
F3         # find
F4         # quit
```

---

## Konfigurasi

Direktori config dicari berurutan:

1. `$MICRO_CONFIG_HOME`
2. `$XDG_CONFIG_HOME/micro`
3. `~/.config/micro`

File penting di dalamnya:

- `settings.json` — opsi default (mis. `syntax`, `tabsize`, `cursorline`)
- `bindings.json` — keybinding kustom

Opsi juga bisa di-set per sesi lewat CLI:

```bash
micro -syntax off file.c
micro -options          # lihat semua opsi
micro -plugin install NAME
micro -plugin list
```

---

## Tips

- `Ctrl-g` selalu membuka help in-editor; shortcut ada di tekan `Alt-g` (keymenu).
- `Ctrl-s` lalu `Ctrl-q` = simpan lalu keluar.
- `Ctrl-e` untuk perintah cepat: `set tabsize 2`, `save`, `quit`, `open`.
- `Alt-n` pada kata yang diseleksi = multi-cursor di semua kemunculan.
- Micro tidak punya mode Normal/Insert seperti Vim: langsung ketik untuk menulis.

# Neovim

Editor terminal (compatibel Vim). Pola inti: Normal mode untuk command, Insert mode untuk menulis. Semua gerakan tanpa keyboard lepas dari home row.

---

## Mode

### i / a / I / A
**Deskripsi:** Masuk Insert mode (menulis).
- `i` = insert sebelum kursor
- `a` = insert setelah kursor
- `I` = insert di awal baris
- `A` = insert di akhir baris

### o / O
**Deskripsi:** Buat baris baru lalu insert.
- `o` = baris baru di bawah
- `O` = baris baru di atas

### Escape
**Deskripsi:** Keluar Insert ke Normal (paling sering dipakai).

### v / V / Ctrl-V
**Deskripsi:** Visual mode.
- `v` = visual per karakter
- `V` = visual per baris
- `Ctrl-V` = visual per kolom (block)

### : (kolon)
**Deskripsi:** Command-line mode. Ketik `:w`, `:q`, dst. Enter untuk eksekusi.

---

## Buka, Simpan, Keluar

```vim
:e FILE        # buka file
:w             # save (write)
:w FILE        # save sebagai file lain
:x             # save + keluar (kembali ke direktori awal)
:wq            # save + keluar (alias :x, alias ZZ)
:q             # keluar (gagal kalau belum save)
:q!            # keluar tanpa save (force)
:qa            # tutup semua (exit Neovim)
:enew          # buffer baru kosong
:tabnew        # tab baru
```

---

## Gerakan Dasar (Normal Mode)

```vim
h j k l        # kiri, bawah, atas, kanan
w              # lompat ke depan word
b              # lompat ke belakang word
e              # lompat ke akhir word
0              # awal baris
$              # akhir baris
gg             # baris pertama file
G              # baris terakhir file
5G             # baris ke-5
{              # lompat ke paragraf ke atas
}              # lompat ke paragraf ke bawah
H M L          # atas, tengah, bawah layar
f<char>       # lompat ke char berikutnya di baris
F<char>       # lompat ke char sebelumnya
t<char>       # lompat sampai sebelum char
T<char>       # lompat sampai sebelum char (mundur)
;              # ulangi f/t terakhir
,              # ulangi f/t terakhir (arah sebaliknya)
```

**Modifikasi:** `dw` hapus word, `3w` lompat 3 word, `5j` turun 5 baris.

---

## Edit & Hapus

```vim
x              # hapus karakter di kursor
dd             # hapus (cut) baris
d$             # hapus sampai akhir baris
dG             # hapus sampai akhir file
d}             # hapus sampai paragraf berikutnya
D              # hapus sisa baris (alias d$)
s              # hapus 1 char + insert
S              # hapus seluruh baris + insert
r<char>       # ganti 1 char tanpa insert
R              # replace mode
cw / cb / c0 / c$   # change word / word mundur / sampai awal / sampai akhir
ci" ci( ci{ ci'    # change di dalam "..." ( ... { ... ' ...
ct]            # change sampai char ]
u              # undo
Ctrl-R         # redo
.              # ulangi edit terakhir
=              # format/indent baris (butuh plugin/formatter)
J              # join baris di bawah ke baris ini
>>             # indent baris ke kanan
<<             # indent baris ke kiri
m<char>       # simpan mark di posisi kursor
'<char>       # lompat ke mark
```

---

## Yank & Paste

```vim
yy             # yank (copy) baris
y$             # yank sampai akhir baris
yaw            # yank word
P              # paste SEBELUM kursor
p              # paste SETELAH kursor
"+y / "+p     # yank/paste ke clipboard sistem (Windows)
"ayy          # yank ke register a
"ap           # paste isi register a
```

Register: `"` = default, `*` = clipboard sistem, `a-z` = register manual.

---

## Cari & Ganti

```vim
/term          # cari ke depan
?term          # cari ke belakang
n              # match berikutnya
N              # match sebelumnya
:hlsearch      # highlight semua match (default nyala)
:noh           # matikan highlight
*              # cari kata di kursor (ke depan)
#              # cari kata di kursor (ke belakang)
:%s/old/new/g  # ganti semua di seluruh file (g = global per baris)
:%s/old/new/gc # sama + konfirmasi per match
:s/old/new     # ganti di baris ini
:g/error/d     # hapus semua baris yang mengandung "error"
```

---

## Buffer (file yang sudah dibuka)

```vim
:ls            # daftar semua buffer
:bn            # buffer berikutnya
:bp            # buffer sebelumnya
:b FILE        # pindah ke buffer FILE
:b#            # pindah ke buffer sebelumnya (switch)
:bd            # hapus buffer (tanpa hapus file)
:bd!           # hapus buffer force (pilihan: :bd FILE)
```

---

## Window / Split

```vim
Ctrl-W s       # split horizontal (baris)
Ctrl-W v       # split vertical (kolom)
Ctrl-W h j k l # pindah antar window
Ctrl-W w       # window berikutnya
Ctrl-W =       # samakan ukuran window
Ctrl-W +       # perbesar window aktif
Ctrl-W -       # perkecil window aktif
Ctrl-W q       # tutup window aktif
Ctrl-W z       # toggle zoom (satu window fullscreen)
```

---

## Undo Tree & Ganti Case

```vim
u              # undo
Ctrl-R         # redo
gUgU           # ubah baris jadi semua UPPERCASE
gugu           # ubah baris jadi semua lowercase
g~             # balik case di visual range
```

---

## Advanced

### Macro (rekam & putar baris)
```vim
qa             # mulai rekam ke register a
.. (edit) ..   # lakukan edit
q              # berhenti rekam
@a             # putar macro a di baris ini
10@a           # putar 10x
:eval '@a@a'   # putar sampai berhenti (hati-hati!)
```

### Jumps (riwayat lompatan)
```vim
Ctrl-O         # lompat ke posisi sebelumnya (jump backward)
Ctrl-I         # lompat ke depan (jump forward, alias Tab)
:marks         # daftar mark
```

### Substitusi per baris (regex)
```vim
:s/\s\+$//     # buang trailing space di baris
:g/\s\+$/s//   # buang trailing space semua baris
:s/^\s\+//     # buang leading space
:%s/^\s\+//g   # buang leading space semua baris (dedent)
```

### Move baris / move file
```vim
:m .           # move baris ke posisi kursor
:m $           # move baris ke akhir file
:m 0           # move baris ke awal file
```

### Visual Block & Edit Banyak Baris
```vim
Ctrl-V         # visual block (pilih banyak baris/kolom)
i              # insert di awal tiap baris (prefix)
a              # append di akhir tiap baris (suffix)
d              # hapus blok
>              # indent blok
<              # dedent blok
y              # yank blok
```

### Fold (lipat fungsi/section)
```vim
za             # toggle fold di baris ini
zR             # buka semua fold
zM             # tutup semua fold
zo / zc        # buka / tutup fold
```

### LSP bawaan (Neovim >= 0.8, perlu bahasa server terpasang)
```vim
K              # hover dokumentasi symbol di kursor
grn            # rename symbol
grr            # lihat referensi
grt            # lompat ke type definition
gd             # lompat ke definisi
e              # daftar diagnostics (error/warning)
Ctrl-W d       # (context-dependent, cek :help)
```

### Terminal in Neovim
```vim
:terminal      # buka terminal shell di split
Ctrl-\ n       # keluar terminal ke Normal mode
i              # masuk lagi ke terminal
```

### Command Line Berguna
```vim
:set number            # tampilkan nomor baris
:set relativenumber    # nomor baris relatif
:set ignorecase        # cari tanpa case
:set smartcase         # case-sensitive kalau ada cap
:set mouse=a           # aktifkan mouse
:set clipboard=unnamed # clipboard sistem default (Windows)
:set splitright        # split di kanan
:set splitbelow        # split di bawah
:help motion.txt       # bantuan gerakan
:help editing.txt      # bantuan edit
:help quickref         # referensi cepat
:q!                    # keluar tanpa save
```

---

## Tips

- `Esc` lalu `p` = paste setelah, `P` = paste sebelum (untuk `yy`)
- `ci"` = ubah isi dalam quote; `c]"` = ubah sampai quote penutup
- `v` lalu `d` = hapus range; `v` lalu `y` = copy range
- Macro + `:g` = edit massal: rekam `qawwq` lalu `:g/pattern/:normal @a`
- `d` = delete (bisa di-paste dengan `p`), `x` = hapus tanpa paste
- `.` (titik) = ulangi edit terakhir — salah satu fitur paling kuat Vim
- `f` + `;` = navigasi cepat tanpa `h j k l`
- Windows: `:set clipboard=unnamed` untuk `"+y` sync ke clipboard sistem
- Belajar bertahap: dulu 3 mode (Normal, Insert, Command) + `h j k l w b e 0 $ gg G dd p / :w :q`

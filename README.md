## Issues and Fixes
1. POST /tasks
- menerima input kosong dan memberi return

{
    "id": 0,
    "title": "",
    "done": false
}
- Bug: id tidak valid "0", setiap post baru diberi id yang sama yaitu "0"
- Perbaikan: mengubah fungsi AddTask sehingga melakukan pengecekan jika ada task sebelumnya dan menggunakan ID setelah task yang sudah ada sehingga ID selalu berbeda
- Bug: title kosong tapi tetap dibuat
- Perbaikan: penambahan validasi di function CreateTask di handler untuk memastikan title wajib ada dan return HTTP 400 jika tidak ada

2. DELETE /tasks/:id
- Bug: delete tetap sukses walaupun task tidak ada
- Perbaikan: buat pengecekan di fuction DeleteTask di handler agar mengecek bahwa ID valid atau tidak dengan Atoi, jika tidak valid return error 400. Setelah itu ubah function DeleteTask di store agar return boolean, jika menemukan ID yang sama dan delete task tersebut akan return true, jika tidak return false, jika return false maka akan return error 404 task not found. Jika true maka return status 200.

3. GET /tasks/:id
- Bug: di function GetTask seharusnya return status code error tidak 200 tapi 404
- Perbaikan: return 404 ketika task tidak ada, return 400 jika request tidak valid/id tidak valid


## Improvements:
1. Validasi Input

Menambahkan validasi untuk memastikan bahwa field title tidak kosong dan mengembalikan HTTP 400 jika input tidak valid.

2. Perbaikan Generasi ID

Meningkatkan mekanisme pembuatan ID dengan cara mengambil ID dari task terakhir yang ada, sehingga tidak lagi menggunakan nilai statis dan setiap task memiliki ID yang unik.

3. Penambahan Endpoint Root

Menambahkan endpoint / untuk memastikan bahwa API berjalan dengan baik dan dapat diakses.

4. Validasi ID pada GetTask

Menambahkan pengecekan apakah ID yang diberikan valid atau tidak pada fungsi GetTask, serta mengembalikan HTTP 400 jika format ID tidak valid.
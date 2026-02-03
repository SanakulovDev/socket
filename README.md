# Socket File Transfer Project

Ushbu loyiha TCP soketlari orqali oddiy fayl uzatishni amalga oshiradigan mijoz (client) va server (server) dasturlarini o'z ichiga oladi.

## Loyiha tuzilishi

- **server/server.go**: Server tomoni. 9000-portni tinglaydi va kelgan fayllarni qabul qilib, `qabul_qilingan.dat` nomi bilan saqlaydi.
- **client/client.go**: Mijoz tomoni. Serverga ulanadi va belgilangan faylni (`test.jpg`) serverga yuboradi.

## Talablar

- Go dasturlash tili o'rnatilgan bo'lishi kerak (Go 1.16 yoki yangiroq tavsiya etiladi).

## Ishga tushirish

### 1. Serverni ishga tushirish

Avval serverni ishga tushiring, shunda u ulanishlarni qabul qilishga tayyor bo'ladi:

```bash
go run server/server.go
```

Server ishga tushganda quyidagi xabarni ko'rasiz:

> Server fayl kutmoqda (Port 9000)...

### 2. Mijozni ishga tushirish (Fayl yuborish)

Boshqa bir terminal oynasida mijoz dasturini ishga tushiring.

**Eslatma:** Mijoz dasturi `test.jpg` faylini qidiradi. Loyiha papkasida shu nomdagi fayl borligiga ishonch hosil qiling yoki `client/client.go` faylidagi `fileName` o'zgaruvchisini o'zgartiring.

```bash
go run client/client.go
```

Muvaffaqiyatli yuborilganda quyidagi xabarni ko'rasiz:

> Serverga ulandik. Yuborish boshlandi...
> Muvaffaqiyatli! [baytlar_soni] bayt yuborildi.

Server tomonida esa:

> Yangi ulanish! Fayl qabul qilinyapti...
> Tugadi! [baytlar_soni] bayt qabul qilindi.

## Eslatmalar

- Qabul qilingan fayl loyiha papkasida `qabul_qilingan.dat` nomi bilan saqlanadi.
- Agar fayl nomini yoki turlarini o'zgartirmoqchi bo'lsangiz, kodga tegishli o'zgartirishlar kiritishingiz mumkin.

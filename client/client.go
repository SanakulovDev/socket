package main

import (
	"fmt"
	"io"
	"net"
	"os"
)

func main() {
	// Jo'natiladigan fayl nomi (o'zingizda bor fayl nomini yozing)
	fileName := "test.jpg" 

	// 1. Faylni ochamiz
	file, err := os.Open(fileName)
	if err != nil {
		fmt.Println("Fayl topilmadi. Iltimos shu nomda fayl yarating yoki nomini o'zgartiring:", err)
		return
	}
	defer file.Close()

	// 2. Serverga ulanamiz
	conn, err := net.Dial("tcp", "localhost:9000")
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	fmt.Println("Serverga ulandik. Yuborish boshlandi...")

	// 3. SEHRLI QATOR: io.Copy
	// Bu safar Diskdan (file) -> Tarmoqqa (conn) ko'chiramiz
	bytesSent, err := io.Copy(conn, file)
	if err != nil {
		fmt.Println("Yuborishda xato:", err)
	}

	fmt.Printf("Muvaffaqiyatli! %d bayt yuborildi.\n", bytesSent)
}
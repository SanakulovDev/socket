package main

import (
	"fmt"
	"io"
	"net"
	"os"
)

func main() {
	// 1. Portni ochamiz
	listener, err := net.Listen("tcp", ":9000")
	if err != nil {
		panic(err)
	}
	defer listener.Close()

	fmt.Println("Server fayl kutmoqda (Port 9000)...")

	for {
		// 2. Ulanishni qabul qilamiz
		conn, err := listener.Accept()
		if err != nil {
			continue
		}

		// Har bir fayl uchun alohida goroutine
		go receiveFile(conn)
	}
}

func receiveFile(conn net.Conn) {
	defer conn.Close()
	fmt.Println("Yangi ulanish! Fayl qabul qilinyapti...")

	// 3. Yangi bo'sh fayl yaratamiz
	// Hozircha nomini statik "qabul_qilingan.dat" deb qo'yamiz
	newFile, err := os.Create("qabul_qilingan.dat")
	if err != nil {
		fmt.Println("Fayl yaratishda xato:", err)
		return
	}
	defer newFile.Close()

	// 4. SEHRLI QATOR: io.Copy
	// Bu funksiya tarmoqdan (conn) kelgan baytlarni to'g'ridan-to'g'ri
	// faylga (newFile) ko'chirib o'tadi.
	// Buffer (idish) haqida o'zi qayg'uradi.
	bytesReceived, err := io.Copy(newFile, conn)
	if err != nil {
		fmt.Println("Ko'chirishda xato:", err)
	}

	fmt.Printf("Tugadi! %d bayt qabul qilindi.\n", bytesReceived)
}

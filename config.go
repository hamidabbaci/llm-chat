package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

var apiKey string
var dbPassword string

func loadConfig() {
	// اگه فایل .env وجود داشت (یعنی محلی روی خودمون هستیم)، بخونش
	// اگه نبود (یعنی روی Render هستیم)، مشکلی نیست؛ متغیرها از قبل ست شدن
	_ = godotenv.Load()

	apiKey = os.Getenv("GEMINI_API_KEY")
	dbPassword = os.Getenv("DB_PASSWORD")

	if apiKey == "" {
		log.Fatal("خطا: GEMINI_API_KEY تنظیم نشده")
	}
	if dbPassword == "" {
		log.Fatal("خطا: DB_PASSWORD تنظیم نشده")
	}
}

package config

import(
	"log"
	"application/models"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/driver/sqlite"

)

var DB *gorm.DB

func ConnectDatabase(){
	var err error
	DB, err = gorm.Open(sqlite.Open("todolist.db"),&gorm.Config{
		Logger : logger.Default.LogMode(logger.Info),
	})
	
	if err != nil {
		log.Fatal("gagal koneksi ke database", err)
	}
	
	log.Println("terkoneksi ke database!")

	err = DB.AutoMigrate(&models.Todo{},&models.NotificationLog{})
	if err != nil {
		log.Fatal("gagal AutoMigrate", err)
	}

	log.Println("migrasi tabel berhasil!")
}

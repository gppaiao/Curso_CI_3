package database

import (
	"log"
	"net"
	"net/url"
	"os"

	"github.com/guilhermeonrails/api-go-gin/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConectaComBancoDeDados() {
	sslMode := os.Getenv("DBSSLMODE")
	if sslMode == "" {
		sslMode = "disable"
	}
	conexao := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(os.Getenv("USER"), os.Getenv("PASSWORD")),
		Host:     net.JoinHostPort(os.Getenv("HOST"), os.Getenv("DBPORT")),
		Path:     "/" + os.Getenv("DBNAME"),
		RawQuery: url.Values{"sslmode": {sslMode}}.Encode(),
	}
	db, err := gorm.Open(postgres.Open(conexao.String()))
	if err != nil {
		log.Panic("Erro ao conectar com banco de dados")
	}

	if err := db.AutoMigrate(&models.Aluno{}); err != nil {
		log.Panicf("Erro ao migrar banco de dados: %v", err)
	}
	DB = db
}

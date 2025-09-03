package database

import (
	"log"
	"os"
	"time"
	"github.com/guilhermeonrails/api-go-gin/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConectaComBancoDeDados() {
	endereco := os.Getenv("DB_HOST")
	usuario := os.Getenv("DB_USER")
	senha := os.Getenv("DB_PASSWORD")
	nomeBanco := os.Getenv("DB_NAME")
	portaBanco := os.Getenv("DB_PORT")
	stringDeConexao := "host=" + endereco + " user=" + usuario + " password=" + senha + " dbname=" + nomeBanco + " port=" + portaBanco + " sslmode=disable"

	var err error
	// Tenta se conectar várias vezes antes de falhar
	for i := 0; i < 10; i++ {
		DB, err = gorm.Open(postgres.Open(stringDeConexao))
		if err == nil {
			break
		}
		log.Println("Banco não disponível ainda, tentando novamente em 2 segundos...")
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Panic("Erro ao conectar com banco de dados:", err)
	}

	_ = DB.AutoMigrate(&models.Aluno{})
}

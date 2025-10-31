package migrator

import (
	db "em-subscriptions/database"
	"errors"
	"fmt"
	"log"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func RunMigrations() {
	connStr := db.ConnStr()
	log.Println("migrator: running")
	fmt.Println(connStr)
	m, err := migrate.New(
		"file://migrator/migrations",
		connStr,
	)
	if err != nil {
		log.Println(err)
		return
	}

	if err := m.Up(); err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			log.Println("migrator: no changes to apply")
			return
		}
		log.Panic(err)
	}
	log.Println("migrator: changes applied")
}

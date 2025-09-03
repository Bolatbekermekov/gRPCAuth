package main

import (
	"errors"
	"flag"
	"fmt"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	var (
		migrationsPath  string
		migrationsTable string

		down   bool // --down: откатить на 1 миграцию
		steps  int  // --steps=N: шаги (положительное = вверх, отрицательное = вниз)
		to     int  // --to=N: мигрировать к конкретной версии
		drop   bool // --drop: удалить все объекты, как RESET
		forceV int  // --force=N: принудительно установить версию (для dirty-стейта)
	)

	flag.StringVar(&migrationsPath, "migrations-path", "", "path to migrations (folder)")
	flag.StringVar(&migrationsTable, "migrations-table", "migrations", "name of migrations table")

	flag.BoolVar(&down, "down", false, "migrate one step down")
	flag.IntVar(&steps, "steps", 0, "migrate N steps (negative to go down)")
	flag.IntVar(&to, "to", -1, "migrate to a specific version")
	flag.BoolVar(&drop, "drop", false, "drop everything (dangerous)")
	flag.IntVar(&forceV, "force", -1, "force set version (use to fix dirty state)")

	flag.Parse()

	if migrationsPath == "" {
		panic("migrations-path is required")
	}

	// DSN твоей базы
	dsn := "postgres://postgres:Aa03031976@localhost:5432/AuthgRPC?sslmode=disable"

	// задать имя таблицы миграций
	if strings.Contains(dsn, "?") {
		dsn += "&x-migrations-table=" + migrationsTable
	} else {
		dsn += "?x-migrations-table=" + migrationsTable
	}

	m, err := migrate.New("file://"+migrationsPath, dsn)
	if err != nil {
		panic(fmt.Errorf("failed to init migrate: %w", err))
	}
	defer func() {
		srcErr, dbErr := m.Close()
		if srcErr != nil || dbErr != nil {
			fmt.Printf("close warnings: source=%v db=%v\n", srcErr, dbErr)
		}
	}()

	// Опционально починить dirty-стейт
	if forceV >= 0 {
		if err := m.Force(forceV); err != nil {
			panic(fmt.Errorf("failed to force version: %w", err))
		}
		fmt.Printf("forced version to %d\n", forceV)
	}

	switch {
	case drop:
		// Полный дроп схемы (осторожно!)
		if err := m.Drop(); err != nil {
			panic(fmt.Errorf("failed to drop: %w", err))
		}

		fmt.Println("schema dropped")
		return

	case to >= 0:
		// Миграция к точной версии
		if err := m.Migrate(uint(to)); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			panic(fmt.Errorf("failed to migrate to version %d: %w", to, err))
		}
		fmt.Printf("migrated to version %d\n", to)
		return

	case steps != 0:
		// Шаги вверх/вниз (отрицательное = вниз)
		if err := m.Steps(steps); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			panic(fmt.Errorf("failed to migrate steps=%d: %w", steps, err))
		}
		fmt.Printf("migrated steps=%d\n", steps)
		return

	case down:
		// Один шаг вниз
		if err := m.Steps(-1); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			panic(fmt.Errorf("failed to migrate down 1 step: %w", err))
		}
		fmt.Println("migrated down 1 step")
		return

	default:
		// По умолчанию — вверх (до последней)
		if err := m.Up(); err != nil {
			if errors.Is(err, migrate.ErrNoChange) {
				fmt.Println("no migrations to apply")

				return
			}

			panic(err)
		}

		fmt.Println("migrations applied")
	}
}

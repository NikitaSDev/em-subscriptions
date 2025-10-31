package db

import (
	"database/sql"
	"em-subscriptions/models"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"

	_ "github.com/lib/pq"
)

var Db *sql.DB

var (
	ErrNotFound = errors.New("not found")
)

func ConnectDB() error {
	var err error
	connStr := ConnStr()
	fmt.Println(connStr)
	Db, err = sql.Open("postgres", connStr)
	if err != nil {
		return err
	}

	log.Println("DB connected")
	return nil
}

func ConnStr() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:5432/%s?sslmode=disable",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_NAME"),
	)
}

func Create(s models.Subscription) error {
	query := `INSERT INTO subscriptions (service_name, user_id, price, start_date, finish_date)
		VALUES ($1, $2, $3, $4, $5)`

	_, err := Db.Exec(query,
		sql.Named("service_name", s.ServiceName),
		sql.Named("user_id", s.UserID),
		sql.Named("price", s.Price),
		sql.Named("start_date", s.StartDate),
		sql.Named("finish_date", s.FinishDate),
	)
	if err != nil {
		log.Println(err)
		return err
	}

	log.Printf("created: %+v", s)

	return nil
}

func Get(id string) (models.Subscription, error) {
	var res models.Subscription
	res, err := getByID(id)
	if err != nil {
		return res, err
	}
	return res, nil
}

func Update(id string, s models.Subscription) error {
	_, err := getByID(id)
	if err != nil {
		return err
	}

	query := `UPDATE subscriptions
		SET
			service_name = $1,
			user_id = $2,
			price = $3,
			start_date = $4,
			finish_date = $5
		WHERE
		id = $6`
	_, err = Db.Exec(query,
		sql.Named("service_name", s.ServiceName),
		sql.Named("user_id", s.UserID),
		sql.Named("price", s.Price),
		sql.Named("start_date", s.StartDate),
		sql.Named("finish_date", s.FinishDate),
		sql.Named("id", id),
	)
	if err != nil {
		fmt.Println(err)
		return err
	}

	log.Printf("updated id: %s", id)

	return nil
}

func Delete(id string) error {
	_, err := getByID(id)
	if err != nil {
		return err
	}

	query := `DELETE FROM subscriptions
		WHERE subscriptions.id = $1`
	_, err = Db.Exec(query,
		sql.Named("id", id),
	)
	if err != nil {
		fmt.Println(err)
		return err
	}

	log.Printf("deleted id: %s", id)

	return nil
}

func Close() {
	err := Db.Close()
	if err != nil {
		log.Printf("cannot disconnect to DB: %s", err.Error())
		return
	}
	log.Print("DB disconnected")
}

func getByID(id string) (models.Subscription, error) {
	var s models.Subscription
	query := `SELECT
			service_name,
			user_id,
			price,
			start_date,
			finish_date
		FROM subscriptions
		WHERE subscriptions.id = $1
		LIMIT 1`

	row := Db.QueryRow(query,
		sql.Named("id", id),
	)

	err := row.Scan(&s.ServiceName, &s.UserID, &s.Price, &s.StartDate, &s.FinishDate)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Printf("not found id: %s", id)
			return s, ErrNotFound
		}
		log.Println(err)
		return s, err
	}

	log.Printf("read id: %s", id)
	return s, nil
}

func Amount(args map[string]any) (int64, error) {
	var amount sql.NullInt64
	query := `SELECT SUM(price) FROM subscriptions`
	named := make([]any, 0, len(args))
	filter := make([]string, 0, len(args))

	i := 0
	for k := range args {
		v, ok := args[k]
		if !ok {
			continue
		}
		i++
		switch {
		case strings.HasSuffix(k, "_date_begin"):
			{
				field, _ := strings.CutSuffix(k, "_begin")
				filter = append(filter, fmt.Sprintf("%s >= $%d", field, i))
			}
		case strings.HasSuffix(k, "_date_end"):
			{
				field, _ := strings.CutSuffix(k, "_end")
				filter = append(filter, fmt.Sprintf("%s <= $%d", field, i))
			}
		default:
			{
				filter = append(filter, fmt.Sprintf("%s = $%d", k, i))
			}
		}
		named = append(named, sql.Named(k, v))
	}
	if len(filter) > 0 {
		query += " WHERE %s"
		query = fmt.Sprintf(query, strings.Join(filter, " AND "))
	}
	row := Db.QueryRow(query, named...)

	err := row.Scan(&amount)
	if err != nil {
		log.Println(err)
		return 0, err
	}
	return amount.Int64, nil
}

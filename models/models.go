package models

import (
	"fmt"
	"strings"
	"time"
)

const (
	inputDateLayout = "02-2006"
	dbDateLayout    = "2006-02"
)

// Subscription represents the model of subsription
// @HeaderParameters Subscription
type Subscription struct {
	ServiceName string `json:"service_name"`
	UserID      string `json:"user_id"`
	Price       int64  `json:"price"`
	StartDate   string `json:"start_date"`
	FinishDate  string `json:"finish_date,omitempty"`
}

func (s Subscription) CheckKeyFields() (bool, error) {
	var empty []string
	if s.ServiceName == "" {
		empty = append(empty, "service_name")
	}

	if s.UserID == "" {
		empty = append(empty, "user_id")
	}

	if len(empty) > 0 {
		return false, fmt.Errorf("values required: %s", strings.Join(empty, ", "))
	}

	return true, nil
}

func (s Subscription) CheckFields() (bool, error) {
	var empty []string

	start_masage := "values required: "
	_, err := s.CheckKeyFields()
	if err != nil {
		empty = append(empty, err.Error())
		start_masage = ""
	}

	if s.Price == 0 {
		empty = append(empty, "price")
	}

	if s.StartDate == "" {
		empty = append(empty, "start_date")
	}

	if len(empty) > 0 {
		return false, fmt.Errorf("%s%s", start_masage, strings.Join(empty, ", "))
	}

	return true, nil
}

func (s *Subscription) ConvertDates() error {
	return s.convertDates(true)
}

func (s *Subscription) ReConvertDates() error {
	return s.convertDates(false)
}

func (s *Subscription) convertDates(forInternal bool) error {
	d, err := convertDate(s.StartDate, forInternal)
	if err != nil {
		return err
	}
	s.StartDate = d

	if s.FinishDate != "" {
		d, err := convertDate(s.FinishDate, forInternal)
		if err != nil {
			return err
		}
		s.FinishDate = d
	}

	return nil
}

func ConvertDate(d string) (string, error) {
	return convertDate(d, true)
}

func ReConvertDate(d string) (string, error) {
	return convertDate(d, false)
}

func convertDate(d string, forInternal bool) (string, error) {
	inputLayout := inputDateLayout
	outputLayout := dbDateLayout
	if !forInternal {
		inputLayout = dbDateLayout
		outputLayout = inputDateLayout
	}

	t, err := time.Parse(inputLayout, d)
	if err != nil {
		return "", err
	}
	return t.Format(outputLayout), nil
}

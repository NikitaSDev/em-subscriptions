package handlers

import (
	"bytes"
	db "em-subscriptions/database"
	"em-subscriptions/models"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
)

var errNotSupportedMethod = errors.New("unsuppported method")

func HandleSubscription(w http.ResponseWriter, req *http.Request) {
	switch req.Method {
	case http.MethodGet:
		getSubscription(w, req)
	case http.MethodPost:
		addSubscription(w, req)
	case http.MethodPut:
		updateSubscription(w, req)
	case http.MethodDelete:
		deleteSubscription(w, req)
	default:
		log.Println(errNotSupportedMethod)
		http.Error(w, errNotSupportedMethod.Error(), http.StatusBadRequest)
	}
}

func Amount(w http.ResponseWriter, req *http.Request) {
	switch req.Method {
	case http.MethodGet:
		getAmount(w, req)
	default:
		log.Println(errNotSupportedMethod)
		http.Error(w, errNotSupportedMethod.Error(), http.StatusBadRequest)
	}
}

func addSubscription(w http.ResponseWriter, req *http.Request) {
	var s models.Subscription
	var buf bytes.Buffer

	_, err := buf.ReadFrom(req.Body)
	if err != nil {
		log.Println(err.Error())
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := json.Unmarshal(buf.Bytes(), &s); err != nil {
		log.Println(err.Error())
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if ok, err := s.CheckFields(); !ok {
		log.Println(err.Error())
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err = s.ConvertDates(); err != nil {
		log.Println(err.Error())
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err = db.Create(s)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func updateSubscription(w http.ResponseWriter, req *http.Request) {
	var s models.Subscription
	var buf bytes.Buffer

	id := req.URL.Query().Get("id")
	if id == "" {
		text := fmt.Sprintf("required: %s", "id")
		log.Println(text)
		http.Error(w, text, http.StatusBadRequest)
		return
	}

	_, err := buf.ReadFrom(req.Body)
	if err != nil {
		log.Println(err.Error())
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := json.Unmarshal(buf.Bytes(), &s); err != nil {
		log.Println(err.Error())
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if ok, err := s.CheckFields(); !ok {
		log.Println(fmt.Sprintf("id: %s,", id), err.Error())
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err = s.ConvertDates(); err != nil {
		log.Println(fmt.Sprintf("id: %s,", id), err.Error())
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err = db.Update(id, s)
	if err != nil {
		log.Println(err.Error())
		if errors.Is(err, db.ErrNotFound) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

}

func deleteSubscription(w http.ResponseWriter, req *http.Request) {
	id := req.URL.Query().Get("id")
	if id == "" {
		text := fmt.Sprintf("required: %s", "id")
		log.Println(text)
		http.Error(w, text, http.StatusBadRequest)
	}

	err := db.Delete(id)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

}

func getSubscription(w http.ResponseWriter, req *http.Request) {
	id := req.URL.Query().Get("id")
	if id == "" {
		text := fmt.Sprintf("required: %s", "id")
		log.Println(text)
		http.Error(w, text, http.StatusBadRequest)
	}

	s, err := db.Get(id)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, db.ErrNotFound) {
			status = http.StatusNotFound
		}
		http.Error(w, err.Error(), status)
		return
	}

	err = s.ReConvertDates()
	if err != nil {
		log.Println(err.Error())
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	res, err := json.Marshal(s)
	if err != nil {
		log.Print(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("content-type", "application/json; charset=UTF-8")
	w.Write([]byte(res))
}

func getAmount(w http.ResponseWriter, req *http.Request) {
	args := make(map[string]any)
	keys := []string{
		"service_name",
		"user_id",
		"start_date_begin",
		"start_date_end",
	}

	for _, key := range keys {
		v := req.URL.Query().Get(key)
		if v != "" {
			args[key] = v
			if key == "start_date_begin" || key == "start_date_end" {
				d, err := models.ConvertDate(v)
				if err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				args[key] = d
			}
		}
	}

	amount, err := db.Amount(args)
	if err != nil {
		log.Print(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	fmt.Fprintf(w, "%d", amount)
}

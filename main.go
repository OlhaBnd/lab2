package main

import (
	"html/template"
	"log"
	"net/http"
	"time"
)

// структура одного датчика
type Sensor struct {
	Name  string
	Value float64
	Unit  string
}

// основна структура
type PowerUnit struct {
	Name        string
	Temperature int
	Power       int
	IsWorking   bool
	Time        string
	Sensors     []Sensor
}

func handler(w http.ResponseWriter, r *http.Request) {
	log.Println("Запит:", r.URL.Path)

	// приклад даних (імітація JSON -> struct)
	data := PowerUnit{
		Name:        "Енергоблок №2",
		Temperature: 560,
		Power:       320,
		IsWorking:   true,
		Time:        time.Now().Format("02-01-2006 15:04:05"),
		Sensors: []Sensor{
			{"Температура котла", 560, "°C"},
			{"Тиск", 12.5, "MPa"},
			{"Вібрація", 0.02, "мм"},
		},
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, err.Error(), 500)
	}
}

func main() {
	http.HandleFunc("/", handler)

	log.Println("Сервер запущено: http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

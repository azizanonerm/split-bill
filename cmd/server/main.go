package main

import (
	"html/template"
	"log"
	"net/http"
	"sync"
	"time"
)

var (
	store Store
	mu    sync.RWMutex
)

func main() {
	if err := loadStore(); err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/", dashboardHandler)
	http.HandleFunc("/groups/new", groupFormHandler)
	http.HandleFunc("/groups/", groupPathHandler)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	log.Println("Split Bill berjalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func render(w http.ResponseWriter, files []string, data any) {
	funcs := template.FuncMap{
		"rupiah": formatRupiah,
		"date":   func(value time.Time) string { return value.Format("02 Jan 2006") },
		"initial": func(value string) string {
			if value == "" {
				return "?"
			}
			return string([]rune(value)[0])
		},
	}

	tmpl, err := template.New("layout.html").Funcs(funcs).ParseFiles(files...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

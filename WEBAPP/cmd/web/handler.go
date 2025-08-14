package main

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"text/template"
)

func (app *application) Home(w http.ResponseWriter, r *http.Request) {
	err := app.render(w, r, "home.page.gohtml", &TemplateData{})
	fmt.Println(err)
}

type TemplateData struct {
	IP   string
	Data map[string]any
}

func (app *application) render(w http.ResponseWriter, r *http.Request, t string, data *TemplateData) error {
	// parse the template from disk
	wd, _ := os.Getwd()
	path := filepath.Join(wd, "templates", t)

	parsedTemplate, err := template.ParseFiles(path)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return err
	}

	//execute the template, passing it data, if any
	err = parsedTemplate.Execute(w, data)
	if err != nil {
		return err
	}
	return nil
}

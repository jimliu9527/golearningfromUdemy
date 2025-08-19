package main

import (
	"fmt"
	"html/template"
	"net/http"
	"path"
)

var pathToTemplate = "./templates/"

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
	parsedTemplate, err := template.ParseFiles(path.Join(pathToTemplate, t))

	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return err
	}

	data.IP = app.ipFromContext(r.Context())

	//execute the template, passing it data, if any
	err = parsedTemplate.Execute(w, data)
	if err != nil {
		return err
	}
	return nil
}

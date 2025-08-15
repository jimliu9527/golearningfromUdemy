package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func Test_application_handler(t *testing.T) {
	tests := []struct {
		name               string
		url                string
		expectedStatusCode int
	}{
		{"home", "/", http.StatusOK},
		{"404", "/fish", http.StatusNotFound},
	}

	app := application{}
	routes := app.routes()

	// create a test server
	ts := httptest.NewTLSServer(routes)
	defer ts.Close()

	pathToTemplate = "./../../templates"

	for _, test := range tests {
		resp, err := ts.Client().Get(ts.URL + test.url)
		if err != nil {
			t.Log(err)
			t.Fatal(err)
		}
		if resp.StatusCode != test.expectedStatusCode {
			t.Errorf("for %s: expected status %d, but got %d", test.name, test.expectedStatusCode, resp.StatusCode)
		}
	}

}

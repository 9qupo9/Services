package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strings"
)

type APIEndpoint struct {
	Label       string
	URL         string
	Command     string
	Description string
}

type APISection struct {
	Title     string
	Endpoints []APIEndpoint
}

type PageData struct {
	MainTitle string
	Sections  []APISection
}

type TemplateData struct {
	CurrentPage string
	PageTitle   string
	Blocks      []PageData
}

func main() {
	
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/api-sync", apiSyncHandler)
	http.HandleFunc("/installation", installationHandler)
	http.HandleFunc("/upgrade", upgradeHandler)
	http.HandleFunc("/cheat-sheet", cheatSheetHandler)

	fmt.Println("Сервер запущен на http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/api-sync", http.StatusFound)
}

func apiSyncHandler(w http.ResponseWriter, r *http.Request) {
	data := getApiSyncData()
	renderPage(w, "api-sync", "API & Sync", data)
}

func installationHandler(w http.ResponseWriter, r *http.Request) {
	data := getInstallationData()
	renderPage(w, "installation", "Installation", data)
}

func upgradeHandler(w http.ResponseWriter, r *http.Request) {
	data := getUpgradeData()
	renderPage(w, "upgrade", "Upgrade", data)
}

func cheatSheetHandler(w http.ResponseWriter, r *http.Request) {
	data := getCheatSheetData()
	renderPage(w, "cheat-sheet", "Cheat Sheet", data)
}

func renderPage(w http.ResponseWriter, currentPage, pageTitle string, blocks []PageData) {
	tmpl := template.Must(template.New("index.html").Funcs(template.FuncMap{
		"hasPrefix": func(s, prefix string) bool {
			return len(s) >= len(prefix) && s[:len(prefix)] == prefix
		},
		"trimSpace": func(s string) string {
			lines := strings.Split(s, "\n")
			if len(lines) > 0 && strings.TrimSpace(lines[0]) == "" {
				lines = lines[1:]
			}
			return strings.Join(lines, "\n")
		},
	}).ParseFiles("templates/index.html"))

	templateData := TemplateData{
		CurrentPage: currentPage,
		PageTitle:   pageTitle,
		Blocks:      blocks,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	tmpl.Execute(w, templateData)
}
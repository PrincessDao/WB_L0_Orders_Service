package httpserver

import (
	"net/http"
	"os"
	"path/filepath"
	"wb-l0-orders-service/usecase"
)

type Router struct {
	handlers *Handlers
}

func NewRouter(service *usecase.OrderService) *Router {
	return &Router{
		handlers: NewHandlers(service),
	}
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	path := req.URL.Path

	if path == "/" {
		r.serveRootPage(w, req)
		return
	}

	if path == "/health" {
		r.handlers.HealthCheckHandler(w, req)
		return
	}

	if len(path) > 7 && path[:7] == "/order/" {
		r.handlers.GetOrderHandler(w, req)
		return
	}

	r.handlers.NotFoundHandler(w, req)
}

func (r *Router) serveRootPage(w http.ResponseWriter, req *http.Request) {
	if req.Method != "GET" {
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	htmlPath := r.locateHTMLFile()
	if htmlPath == "" {
		http.Error(w, "HTML файл не найден", http.StatusInternalServerError)
		return
	}

	absPath, err := filepath.Abs(htmlPath)
	if err != nil {
		http.Error(w, "Ошибка получения абсолютного пути", http.StatusInternalServerError)
		return
	}

	http.ServeFile(w, req, absPath)
}

func (r *Router) locateHTMLFile() string {
	possiblePaths := []string{
		"static/index.html",
		"web/index.html", 
		"./web/index.html",
		"../web/index.html",
	}

	for _, path := range possiblePaths {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return ""
}
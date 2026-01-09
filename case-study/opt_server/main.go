package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	_ "net/http/pprof" // register pprof handlers
)

const (
	defaultServerHostname = "localhost"
	defaultServerPort     = 10200
	defaultPprofHostname  = "localhost"
	defaultPprofPort      = 10201
)

type message struct {
	ID      int    `json:"id"`
	Content string `json:"content"`
}

type db struct {
	messages []message
}

var inMemDatabase = db{}

var MessageInMemDB = make([]message, 0)

var bufPool = sync.Pool{
	New: func() any {
		return new(bytes.Buffer)
	},
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	buf := bufPool.Get().(*bytes.Buffer)
	buf.Reset()
	defer bufPool.Put(buf)

	json.NewEncoder(buf).Encode(v)
	w.WriteHeader(status)
	w.Header().Set("Content-Type", "application/json")
	w.Write(buf.Bytes())
}

type listMessageResponse struct {
	Messages []message `json:"messages"`
}

func listMessages(w http.ResponseWriter, r *http.Request) {
	response := &listMessageResponse{
		Messages: inMemDatabase.messages,
	}
	writeJSON(w, http.StatusOK, response)
}

type postMessageRequest struct {
	Message message `json:"message"`
}

type postMessageResponse struct {
	Message string `json:"message"`
}

func postMessage(w http.ResponseWriter, r *http.Request) {
	var req postMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "failed to decode request body", http.StatusBadRequest)
		return
	}

	if req.Message.Content == "" {
		http.Error(w, "content must not be empty", http.StatusBadRequest)
	}
	req.Message.ID = len(inMemDatabase.messages) + 1

	inMemDatabase.messages = append(inMemDatabase.messages, req.Message)

	writeJSON(w, http.StatusOK, postMessageResponse{
		Message: "Successfully posted Post with ID" + " " + strconv.Itoa(req.Message.ID),
	})
}

type filterMessageResponse struct {
	Messages []message `json:"messages"`
}

func filterMessages(w http.ResponseWriter, r *http.Request) {
	searchString := r.URL.Query().Get("contains")
	regexPattern := r.URL.Query().Get("regex")
	if searchString != "" && regexPattern != "" {
		http.Error(w, "either specify contains or regex, but not both", http.StatusBadRequest)
	}

	messages := []message{}
	if regexPattern == "" {
		for _, message := range inMemDatabase.messages {
			if strings.Contains(message.Content, searchString) {
				messages = append(messages, message)
			}
		}
	} else {
		re, err := regexp.Compile(regexPattern)
		if err != nil {
			http.Error(w, "failed to compile regex pattern", http.StatusInternalServerError)
		}
		for _, message := range inMemDatabase.messages {
			matches := re.FindAllStringSubmatch(message.Content, -1)
			if len(matches) > 0 {
				messages = append(messages, message)
			}
		}
	}

	response := &filterMessageResponse{
		Messages: messages,
	}
	writeJSON(w, http.StatusOK, response)
}

type countWordsResponse struct {
	Words []string `json:"words"`
	Count int      `json:"count"`
}

func countWords(w http.ResponseWriter, r *http.Request) {
	wordCount := 0
	for _, message := range inMemDatabase.messages {
		wordCount += len(strings.Fields(message.Content))
	}

	words := make([]string, 0, wordCount)
	for _, message := range inMemDatabase.messages {
		words = append(words, strings.Fields(message.Content)...)
	}

	response := &countWordsResponse{
		Words: words,
		Count: wordCount,
	}
	writeJSON(w, http.StatusOK, response)
}

func logStatsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		next.ServeHTTP(w, r)

		log.Printf(
			"%s %s %s",
			r.Method,
			r.URL.Path,
			time.Since(start),
		)
	})
}

func main() {
	serverPort, ok := os.LookupEnv("PORT")
	if !ok {
		serverPort = strconv.Itoa(defaultServerPort)
	}
	serverAddress := defaultServerHostname + ":" + serverPort

	pprofPort, ok := os.LookupEnv("PPROF_SERVER_PORT")
	if !ok {
		pprofPort = strconv.Itoa(defaultPprofPort)
	}
	pprofAddress := defaultPprofHostname + ":" + pprofPort

	pprofMux := http.NewServeMux()
	pprofMux.Handle("/debug/pprof/", http.DefaultServeMux) // pprof attachment

	go func() {
		log.Printf("pprof server running on %s", pprofAddress)
		log.Fatal(http.ListenAndServe(pprofAddress, pprofMux))
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/messages", listMessages)
	mux.HandleFunc("GET /api/v1/filter/messages", filterMessages)
	mux.HandleFunc("GET /api/v1/count/words", countWords)
	mux.HandleFunc("POST /api/v1/message", postMessage)

	handler := logStatsMiddleware(mux)

	srv := &http.Server{
		Addr:         serverAddress,
		Handler:      handler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("server running on %s", serverAddress)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
}

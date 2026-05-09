package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/gorilla/mux"
)

var (
	port       string
	workerSize int
)

func init() {
	flag.StringVar(&port, "port", "8080", "server port")
	flag.IntVar(&workerSize, "worker", 10, "worker size")
}

type job struct {
	request *http.Request
	writer  http.ResponseWriter
	ctx     context.Context
}

func mockRequest(request *http.Request, writer http.ResponseWriter, shutdownCh chan struct{}) {
	// ticker for 3 seconds
	select {
	case <-time.After(3 * time.Second):
		writer.Write([]byte("ok"))
	case <-request.Context().Done():
		writer.WriteHeader(http.StatusServiceUnavailable)
	case <-shutdownCh:
		writer.WriteHeader(http.StatusServiceUnavailable)
	}
}

func main() {
	// flag parsing
	flag.Parse()
	// create a router that router only serv a single endpoint
	jobs := make(chan job, workerSize)
	shutdownCh := make(chan struct{})
	router := mux.NewRouter()
	router.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
		// add the job to a new queue of jobs
		select {
		case <-shutdownCh:
			http.Error(w, http.StatusText(http.StatusServiceUnavailable), http.StatusServiceUnavailable)
			log.Println("shutdown is in progress")
			return

		case jobs <- job{request: r, writer: w, ctx: r.Context()}:
			log.Println("job added")
			w.WriteHeader(http.StatusAccepted)
		case <-r.Context().Done():
			log.Print("job is closed")
		default:
			log.Println("job queue is full")
			w.WriteHeader(http.StatusTooManyRequests)
		}

	}).Methods("GET")
	// create an http server on that port
	srv := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}
	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	wg := &sync.WaitGroup{}
	// start a new worker for each request
	startServer(srv, jobs, wg, shutdownCh)
	shutdown(srv, done, wg, jobs, shutdownCh)
}
func startServer(srv *http.Server, jobs <-chan job, wg *sync.WaitGroup, shutdownCh chan struct{}) {
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()
	// start the workers to handle the jobs
	wg.Add(workerSize)
	for i := 0; i < workerSize; i++ {
		go func() {
			defer wg.Done()
			for job := range jobs {
				handleJob(job, shutdownCh)
			}
		}()
	}
}
func shutdown(srv *http.Server, done <-chan os.Signal, wg *sync.WaitGroup, jobs chan job, shutdownCh chan struct{}) {
	<-done
	log.Println("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	close(shutdownCh)
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server Shutdown:", err)
	}
	close(jobs)

	wg.Wait()

	log.Println("Server exited cleanly")
}

func handleJob(j job, shutdownCh chan struct{}) {
	mockRequest(j.request, j.writer, shutdownCh)
}

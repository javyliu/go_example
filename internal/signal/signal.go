package signal

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func TSignal() {

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	log.Println("server started, PID:", os.Getpid())

	server := &http.Server{
		Addr: ":8085",
		// Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 	w.Header().Set("X-Content-Type-Options", "nosniff")
		// 	fmt.Println(r.URL.Path)
		// 	fmt.Fprintln(w, "hello world")
		// }),
	}

	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		fmt.Println(r.URL.Path)
		fmt.Fprintln(w, "是 HandleFunc 而不是 HandlerFunc")
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		for name, headers := range r.Header {
			for _, h := range headers {
				fmt.Fprintf(w, "%v: %v\n", name, h)
			}
		}
	})

	go server.ListenAndServe()

	<-quit
	log.Println("shutting down server...")
	if err := server.Close(); err != nil {
		log.Println("error shutting down server:", err)
	} else {
		log.Println("server shut down gracefully")
	}
	os.Exit(0)

}

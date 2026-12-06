// The performance sink accepts real callbacks and exposes delivery timing.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"sync"
	"time"
)

type recorder struct {
	mu         sync.Mutex
	seen       map[string]bool
	delays     []float64
	payments   int
	refunds    int
	duplicates int
}

func main() {
	if len(os.Args) > 2 && (os.Args[1] == "get" || os.Args[1] == "reset") {
		client := http.Client{Timeout: 5 * time.Second}
		method := "GET"
		if os.Args[1] == "reset" {
			method = "POST"
		}
		request, err := http.NewRequest(method, os.Args[2], nil)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		res, err := client.Do(request)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer res.Body.Close()
		if res.StatusCode != 200 {
			fmt.Fprintln(os.Stderr, res.Status)
			os.Exit(1)
		}
		if _, err := io.Copy(os.Stdout, res.Body); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	r := recorder{seen: make(map[string]bool)}
	mux := http.NewServeMux()
	mux.HandleFunc("/reset", func(w http.ResponseWriter, req *http.Request) {
		if req.Method != "POST" {
			w.WriteHeader(405)
			return
		}
		r.mu.Lock()
		defer r.mu.Unlock()
		r.seen = make(map[string]bool)
		r.delays = nil
		r.payments = 0
		r.refunds = 0
		r.duplicates = 0
		w.WriteHeader(200)
	})
	mux.HandleFunc("/webhook/pix", func(w http.ResponseWriter, req *http.Request) {
		if req.Method != "POST" {
			w.WriteHeader(405)
			return
		}
		var body struct {
			Pix []struct {
				Horario    time.Time `json:"horario"`
				Devolucoes []struct {
					Horario struct {
						Liquidacao  *time.Time `json:"liquidacao"`
						Solicitacao *time.Time `json:"solicitacao"`
					} `json:"horario"`
				} `json:"devolucoes"`
			} `json:"pix"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, req.Body, 65536)).Decode(&body); err != nil || len(body.Pix) == 0 {
			w.WriteHeader(400)
			return
		}
		now := time.Now()
		r.mu.Lock()
		defer r.mu.Unlock()
		id := req.Header.Get("X-PSP-Simulator-Event-ID")
		if id == "" {
			w.WriteHeader(400)
			return
		}
		if r.seen[id] {
			r.duplicates++
			w.WriteHeader(204)
			return
		}
		r.seen[id] = true
		for _, p := range body.Pix {
			source := p.Horario
			if len(p.Devolucoes) == 0 {
				r.payments++
			} else {
				r.refunds++
				for _, d := range p.Devolucoes {
					if d.Horario.Liquidacao != nil && d.Horario.Liquidacao.After(source) {
						source = *d.Horario.Liquidacao
					}
				}
			}
			r.delays = append(r.delays, float64(now.Sub(source))/float64(time.Millisecond))
		}
		w.WriteHeader(204)
	})
	mux.HandleFunc("/stats", func(w http.ResponseWriter, req *http.Request) {
		r.mu.Lock()
		defer r.mu.Unlock()
		samples := append([]float64(nil), r.delays...)
		sort.Float64s(samples)
		percentile := func(p float64) float64 {
			if len(samples) == 0 {
				return 0
			}
			return samples[int(float64(len(samples)-1)*p)]
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{"payments": r.payments, "refunds": r.refunds, "unique_events": len(r.seen), "duplicates": r.duplicates, "p50_ms": percentile(.5), "p95_ms": percentile(.95), "p99_ms": percentile(.99), "max_ms": percentile(1)}); err != nil {
			return
		}
	})
	server := http.Server{Addr: ":9000", Handler: mux, ReadHeaderTimeout: 3 * time.Second}
	if err := server.ListenAndServe(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

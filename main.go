package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

// Config representa a configuração do teste de carga
type Config struct {
	URL         string
	Requests    int
	Concurrency int
}

// Stats representa as estatísticas coletadas durante o teste
type Stats struct {
	TotalRequests int
	Successful200 int
	StatusCodes   map[int]int
	TotalDuration time.Duration
	StartTime     time.Time
	EndTime       time.Time
	mu            sync.RWMutex
}

// NewStats cria uma nova instância de Stats
func NewStats() *Stats {
	return &Stats{
		StatusCodes: make(map[int]int),
	}
}

// RecordRequest registra o resultado de uma requisição
func (s *Stats) RecordRequest(statusCode int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.TotalRequests++
	s.StatusCodes[statusCode]++

	if statusCode == 200 {
		s.Successful200++
	}
}

// SetDuration define a duração total do teste
func (s *Stats) SetDuration(duration time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.TotalDuration = duration
}

// Worker representa um worker que executa requisições
type Worker struct {
	ID     int
	Client *http.Client
	Stats  *Stats
	URL    string
}

// NewWorker cria uma nova instância de Worker
func NewWorker(id int, url string, stats *Stats) *Worker {
	return &Worker{
		ID:     id,
		Client: &http.Client{Timeout: 30 * time.Second},
		Stats:  stats,
		URL:    url,
	}
}

// Execute executa uma requisição HTTP
func (w *Worker) Execute() {
	resp, err := w.Client.Get(w.URL)
	if err != nil {
		// Em caso de erro de conexão, registrar como status 0
		w.Stats.RecordRequest(0)
		return
	}
	defer resp.Body.Close()

	w.Stats.RecordRequest(resp.StatusCode)
}

// StressTest representa o teste de carga
type StressTest struct {
	Config  *Config
	Stats   *Stats
	Workers []*Worker
}

// NewStressTest cria uma nova instância de StressTest
func NewStressTest(config *Config) *StressTest {
	stats := NewStats()
	workers := make([]*Worker, config.Concurrency)

	for i := 0; i < config.Concurrency; i++ {
		workers[i] = NewWorker(i, config.URL, stats)
	}

	return &StressTest{
		Config:  config,
		Stats:   stats,
		Workers: workers,
	}
}

// Run executa o teste de carga
func (st *StressTest) Run(ctx context.Context) error {
	fmt.Printf("Iniciando teste de carga...\n")
	fmt.Printf("URL: %s\n", st.Config.URL)
	fmt.Printf("Total de requests: %d\n", st.Config.Requests)
	fmt.Printf("Concorrência: %d\n", st.Config.Concurrency)
	fmt.Printf("----------------------------------------\n")

	st.Stats.StartTime = time.Now()

	// Canal para distribuir os requests entre os workers
	requestChan := make(chan int, st.Config.Requests)

	// Canal para sinalizar que todos os workers terminaram
	done := make(chan bool, st.Config.Concurrency)

	// Inicia os workers
	for _, worker := range st.Workers {
		go func(w *Worker) {
			for range requestChan {
				w.Execute()
			}
			done <- true
		}(worker)
	}

	// Distribui os requests
	for i := 0; i < st.Config.Requests; i++ {
		select {
		case requestChan <- i:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	close(requestChan)

	// Aguarda todos os workers terminarem
	for i := 0; i < st.Config.Concurrency; i++ {
		<-done
	}

	st.Stats.EndTime = time.Now()
	st.Stats.SetDuration(st.Stats.EndTime.Sub(st.Stats.StartTime))

	return nil
}

// PrintReport imprime o relatório final
func (st *StressTest) PrintReport() {
	fmt.Printf("\n----------------------------------------\n")
	fmt.Printf("RELATÓRIO DO TESTE DE CARGA\n")
	fmt.Printf("----------------------------------------\n")

	st.Stats.mu.RLock()
	defer st.Stats.mu.RUnlock()

	fmt.Printf("Tempo total de execução: %v\n", st.Stats.TotalDuration)
	fmt.Printf("Total de requests realizados: %d\n", st.Stats.TotalRequests)
	fmt.Printf("Requests com status 200: %d\n", st.Stats.Successful200)
	fmt.Printf("Taxa de sucesso: %.2f%%\n", float64(st.Stats.Successful200)/float64(st.Stats.TotalRequests)*100)

	fmt.Printf("\nDistribuição de códigos de status HTTP:\n")
	for statusCode, count := range st.Stats.StatusCodes {
		if statusCode == 0 {
			fmt.Printf("  Erro de conexão: %d\n", count)
		} else {
			fmt.Printf("  %d: %d\n", statusCode, count)
		}
	}

	// Calcular requests por segundo
	if st.Stats.TotalDuration.Seconds() > 0 {
		rps := float64(st.Stats.TotalRequests) / st.Stats.TotalDuration.Seconds()
		fmt.Printf("\nRequests por segundo: %.2f\n", rps)
	}

	fmt.Printf("----------------------------------------\n")
}

func main() {
	// Parse das flags da linha de comando
	var (
		url         = flag.String("url", "", "URL do serviço a ser testado")
		requests    = flag.Int("requests", 0, "Número total de requests")
		concurrency = flag.Int("concurrency", 0, "Número de chamadas simultâneas")
	)

	flag.Parse()

	// Validação dos parâmetros
	if *url == "" {
		log.Fatal("URL é obrigatória. Use --url=<url>")
	}
	if *requests <= 0 {
		log.Fatal("Número de requests deve ser maior que 0. Use --requests=<número>")
	}
	if *concurrency <= 0 {
		log.Fatal("Número de concorrência deve ser maior que 0. Use --concurrency=<número>")
	}

	// Criar configuração
	config := &Config{
		URL:         *url,
		Requests:    *requests,
		Concurrency: *concurrency,
	}

	// Criar e executar teste de carga
	stressTest := NewStressTest(config)

	ctx := context.Background()
	if err := stressTest.Run(ctx); err != nil {
		log.Fatalf("Erro durante execução do teste: %v", err)
	}

	// Imprimir relatório
	stressTest.PrintReport()
}

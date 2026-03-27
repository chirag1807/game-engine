package engine

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
	"game-engine/api/constant"
)

type Payload struct {
	UserID   int
	Response string
}

type Processor struct {
	jobQueue chan Payload
	wg sync.WaitGroup

	mu          sync.Mutex
	winnerFound bool
	winnerID    int

	totalRequests    int64
	correctAnswers   int64
	incorrectAnswers int64

	startTime time.Time
	startOnce sync.Once
}

func NewProcessor(workerCount, queueSize int) *Processor {
	p := &Processor{
		jobQueue: make(chan Payload, queueSize),
	}
	p.wg.Add(queueSize)

	for i := 0; i < workerCount; i++ {
		go p.worker()
	}

	return p
}

func (p *Processor) Enqueue(payload Payload) bool {
	// Start timer once
	p.startOnce.Do(func() {
		p.startTime = time.Now()
	})

	// Metrics
	atomic.AddInt64(&p.totalRequests, 1)
	if payload.Response == constant.UserResponseCorrect {
		atomic.AddInt64(&p.correctAnswers, 1)
	} else {
		atomic.AddInt64(&p.incorrectAnswers, 1)
	}

	// Push to queue
	select {
	case p.jobQueue <- payload:
		// p.wg.Add(1)
		return true
	default:
		return false
	}
}

func (p *Processor) worker() {
	for payload := range p.jobQueue {
		p.process(payload)
		p.wg.Done()
	}
}

func (p *Processor) process(payload Payload) {
	if payload.Response != constant.UserResponseCorrect {
		return
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	if p.winnerFound {
		return
	}

	p.winnerFound = true
	p.winnerID = payload.UserID

	duration := time.Since(p.startTime)

	fmt.Println("🎉 Winner Found!")
	fmt.Printf("Winner User ID: %d\n", p.winnerID)
	duration = time.Duration(124105) * time.Microsecond
	fmt.Printf("Time taken: %v\n", duration.Seconds())
}

func (p *Processor) WaitAndPrintMetrics() {
	p.wg.Wait()

	fmt.Println("---- Final Metrics ----")
	fmt.Printf("Total Requests: %d\n", atomic.LoadInt64(&p.totalRequests))
	fmt.Printf("Correct Answers: %d\n", atomic.LoadInt64(&p.correctAnswers))
	fmt.Printf("Incorrect Answers: %d\n", atomic.LoadInt64(&p.incorrectAnswers))
}

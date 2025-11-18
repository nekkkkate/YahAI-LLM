package priority

import (
	"container/heap"
	"context"
	"fmt"
	"llm-service-lab/internal/llm"
	"llm-service-lab/internal/models"
	"sync"
	"time"
)

type priorityQueueItem struct {
	ctx                context.Context
	req                models.LLMRequest
	priority           int
	index              int
	timeAtAddedToQueue time.Time
}

type priorityQueue []*priorityQueueItem

func (pq priorityQueue) Len() int { return len(pq) }

func (pq priorityQueue) Less(i, j int) bool {
	if pq[i].priority != pq[j].priority {
		return pq[i].priority > pq[j].priority
	}
	return pq[i].timeAtAddedToQueue.Before(pq[j].timeAtAddedToQueue)
}

func (pq priorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index, pq[j].index = i, j
}

func (pq *priorityQueue) Push(x interface{}) {
	n := len(*pq)
	item := x.(*priorityQueueItem)
	item.index = n
	*pq = append(*pq, item)
}

func (pq *priorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.index = -1
	*pq = old[0 : n-1]
	return item
}

type myScheduler struct {
	mu             sync.Mutex
	service        llm.Service
	queue          *priorityQueue
	isShutdown     bool
	queueStats     models.QueueStats
	totalProcessed int
	totalWaitTime  time.Duration
	worker         sync.WaitGroup
	maxWorkers     int
	active         chan struct{}
	shutdown       chan struct{}
}

func NewPriorityQueueScheduler(service llm.Service) LLMScheduler {
	pq := make(priorityQueue, 0)
	heap.Init(&pq)
	scheduler := &myScheduler{
		service:    service,
		queue:      &pq,
		isShutdown: false,
		queueStats: models.QueueStats{
			QueueLength:     0,
			ActiveRequests:  0,
			TotalProcessed:  0,
			AverageWaitTime: 0,
		},
		totalWaitTime: 0,
		maxWorkers:    10,
		active:        make(chan struct{}, 10),
		shutdown:      make(chan struct{}),
	}
	go scheduler.processQueue()
	return scheduler
}

func (sh *myScheduler) processQueue() {
	for {
		select {
		case <-sh.shutdown:
			return
		default:
			item := sh.getNextItem()
			if item == nil {
				time.Sleep(10 * time.Millisecond)
				continue
			}

			if item.ctx.Err() != nil {
				continue
			}

			sh.worker.Add(1)
			go sh.processItem(item)
		}
	}
}

func (sh *myScheduler) getNextItem() *priorityQueueItem {
	sh.mu.Lock()
	defer sh.mu.Unlock()

	if sh.queue.Len() == 0 {
		return nil
	}

	item := heap.Pop(sh.queue).(*priorityQueueItem)
	sh.queueStats.QueueLength = sh.queue.Len()
	sh.queueStats.ActiveRequests++

	return item
}

func (sh *myScheduler) processItem(item *priorityQueueItem) {
	defer sh.worker.Done()
	defer func() {
		sh.mu.Lock()
		sh.queueStats.ActiveRequests--
		sh.mu.Unlock()
	}()

	sh.active <- struct{}{}
	defer func() { <-sh.active }()

	startTime := time.Now()

	_, err := sh.service.ProcessRequest(item.ctx, item.req)

	sh.mu.Lock()
	sh.queueStats.TotalProcessed++
	waitTime := startTime.Sub(item.timeAtAddedToQueue)
	sh.totalWaitTime += waitTime
	if sh.queueStats.TotalProcessed > 0 {
		sh.queueStats.AverageWaitTime = sh.totalWaitTime / time.Duration(sh.queueStats.TotalProcessed)
	}
	sh.mu.Unlock()

	if err != nil {
		fmt.Printf("Error processing request %s: %v\n", item.req.ID, err)
	}
}
func (sh *myScheduler) SubmitRequest(ctx context.Context, req models.LLMRequest) error {
	sh.mu.Lock()
	defer sh.mu.Unlock()

	if sh.isShutdown {
		return ErrSchedulerIsShutdown
	}

	item := &priorityQueueItem{
		req:                req,
		priority:           req.Priority,
		timeAtAddedToQueue: time.Now(),
		ctx:                ctx,
	}

	heap.Push(sh.queue, item)

	sh.queueStats.QueueLength = sh.queue.Len()

	return nil
}

func (sh *myScheduler) GetStats() models.QueueStats {
	sh.mu.Lock()
	defer sh.mu.Unlock()
	return sh.queueStats
}

func (sh *myScheduler) Shutdown(ctx context.Context) error {
	sh.mu.Lock()
	if sh.isShutdown {
		sh.mu.Unlock()
		return nil
	}

	sh.isShutdown = true
	close(sh.shutdown)
	sh.mu.Unlock()

	done := make(chan struct{})
	go func() {
		sh.worker.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (sh *myScheduler) IsShutdown() bool {
	sh.mu.Lock()
	defer sh.mu.Unlock()
	return sh.isShutdown
}

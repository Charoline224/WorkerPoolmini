package main

import (
	"fmt"
	"sync"
	"time"
)

const MAX_JOBS = 10

type Task struct {
	TaskId int
}

func worker(id int, jobs chan Task, wg *sync.WaitGroup) {
	defer wg.Done()
	for task := range jobs {
		time.Sleep(time.Second * 2) // Simulate processing time
		fmt.Println("Worker", id, "processing task", task.TaskId)
	}
}

func producer(tasks []Task, jobs chan Task) {
	for _, task := range tasks {
		jobs <- task
	}
	close(jobs) //因为producer提供资源，所以它才控制生命周期
}

func main() {
	tasks := make([]Task, 100)
	for i := 0; i < 100; i++ {
		tasks[i] = Task{TaskId: i}
	}
	jobs := make(chan Task, MAX_JOBS)
	wg := sync.WaitGroup{}
	numWorkers := 3
	wg.Add(numWorkers)
	// 先Start worker goroutines，防止在producer发送任务时没有worker接收，导致阻塞
	for i := 0; i < 3; i++ {
		go func(cnt int) {
			worker(cnt, jobs, &wg)
		}(i)
	}
	producer(tasks, jobs)
	wg.Wait()
}

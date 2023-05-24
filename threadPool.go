package main

// type goroutinePool struct {
// 	jobs           chan func()
// 	workers        int
// 	jobsNum        int
// 	finishCallback func()
// }

// func (jobspool *goroutinePool) NewJobPool(workers int, jobsNum int) {
// 	jobspool.jobs = make(chan func(), jobsNum)
// 	jobspool.workers = workers
// 	jobspool.jobsNum = jobsNum
// }

// func (jobspool *goroutinePool) AddJob(job func()) {
// 	jobspool.jobs <- job
// }

// func (jobspool *goroutinePool) Start() {
// 	for i := 0; i < jobspool.workers; i++ {
// 		go func() {
// 			for {
// 				job, ok := <-jobspool.jobs
// 				if !ok {
// 					break
// 				}
// 				job()
// 			}
// 		}()
// 	}

// 	if jobspool.finishCallback != nil {
// 		jobspool.finishCallback()
// 	}

// }

// func (jobspool *goroutinePool) Stop() {
// 	close(jobspool.jobs)
// }

// func (jobspool *goroutinePool) Finish(callback func()) {
// 	jobspool.finishCallback = callback
// }

type Job struct {
	task func()
}

type Worker struct {
	id int
	// 用于通知该worker停止工作
	stopChan chan bool
	// 可以理解为该worker所在的工作池，从中读取job
	jobChan chan Job
}

type JobPool struct {
	jobs       chan Job
	workers    []*Worker
	maxWorkers int
}

func NewWorker(workerId int, jobChannel chan Job) *Worker {
	return &Worker{
		id:       workerId,
		stopChan: make(chan bool),
		jobChan:  jobChannel,
	}
}

func (w *Worker) start() {
	go func() {
		for {
			// 从job channel中读取job
			select {
			case j := <-w.jobChan:
				// 如果chan被关闭，意味着该worker被停止工作
				if j.task == nil {
					return
				}
				// 执行job
				j.task()
			case <-w.stopChan:
				// 收到停止信号，该worker停止工作
				return
			}
		}
	}()
}

func (w *Worker) stop() {
	// 发送停止信号
	w.stopChan <- true
}

func NewJobPool(maxWorkers int) *JobPool {
	jobPool := &JobPool{
		jobs:       make(chan Job),
		maxWorkers: maxWorkers,
	}
	jobPool.start()
	return jobPool
}

func (jobPool *JobPool) start() {
	for i := 0; i < jobPool.maxWorkers; i++ {
		worker := NewWorker(i, jobPool.jobs)
		jobPool.workers = append(jobPool.workers, worker)
		worker.start()
	}
}

func (jobPool *JobPool) Submit(job Job) {
	// 将job写入job channel
	jobPool.jobs <- job
}

func (jobPool *JobPool) Stop() {
	// 关闭job channel
	close(jobPool.jobs)

	// 停止所有worker
	for _, worker := range jobPool.workers {
		worker.stop()
	}
}

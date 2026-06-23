package jobs

import (
	"context"
	"log"
	"sync"

	"github.com/robfig/cron/v3"
)

// Job interface defines the structure for any job that will be scheduled.
type Job interface {
	Name() string
	Schedule() string
	Run(ctx context.Context) error
}

// JobManager manages all scheduled jobs. //////////////////////////////////////////////////////////
type JobManager struct {
	cron *cron.Cron
	jobs []Job
	ctx  context.Context

	started bool
	mu      sync.Mutex
}

func NewJobManager(ctx context.Context) *JobManager {
	return &JobManager{
		cron: cron.New(
			cron.WithSeconds(),
			cron.WithChain(
				cron.Recover(cron.DefaultLogger),
				cron.SkipIfStillRunning(cron.DefaultLogger),
			),
		),
		jobs: []Job{},
		ctx:  ctx,
	}
}

// RegisterJob adds a job to the job manager.
func (jm *JobManager) RegisterJob(job Job) {
	jm.jobs = append(jm.jobs, job)
}

func (jm *JobManager) Start() error {
	jm.mu.Lock()
	defer jm.mu.Unlock()

	if jm.started {
		return nil
	}

	for _, j := range jm.jobs {
		job := j // capture loop variable

		_, err := jm.cron.AddFunc(job.Schedule(), func() {
			log.Printf("Starting job: %s", job.Name())

			if err := job.Run(jm.ctx); err != nil {
				log.Printf("Job %s failed: %v", job.Name(), err)
				return
			}

			log.Printf("Job %s completed", job.Name())
		})

		if err != nil {
			return err
		}
	}

	jm.cron.Start()
	jm.started = true

	log.Println("Scheduler started")

	return nil
}

func (jm *JobManager) Stop() {
	jm.mu.Lock()

	if !jm.started {
		jm.mu.Unlock()
		return
	}

	jm.started = false
	jm.mu.Unlock()

	log.Println("Stopping scheduler...")

	stopCtx := jm.cron.Stop()

	// Wait for currently running jobs to finish
	<-stopCtx.Done()

	log.Println("Scheduler stopped")
}

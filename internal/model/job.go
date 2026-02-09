package model

// NO-VIBE
// Defines the Job struct representing a task with its metadata and status.
// Critical  valid state transitions, status enums, and invariants must be explicitly defined.

import(
	"time"
)

type JobStatus string

const(
	StatusPending 		JobStatus="PENDING"
	StatusInProgress	JobStatus="IN_PROGRESS"
	StatusSucceeded		JobStatus="SUCCEEDED"
	StatusRetrying		JobStatus="RETRYING"
	StatusDead			JobStatus="DEAD"
)


	type Job struct{
		ID  			string 		`json:"id" db:"id"`
		JobType  		string		`json:"job_type" db:"job_type"`
		Payload  		[]byte		`json:"payload" db:"payload"`
		Status  		JobStatus	`json:"status" db:"status"`
		Attempts  		int			`json:"attempts" db:"attempts"`
		MaxAttempts  	int			`json:"max_attempts" db:"max_attempts"`
		RunAt  			time.Time	`json:"run_at" db:"run_at"`
		LastError  		string		`json:"last_error" db:"last_error"`
		CreatedAt  		time.Time	`json:"created_at" db:"created_at"`
	}

	func (j *Job) IsTerminal() (bool){
		return j.Status==StatusSucceeded || j.Status==StatusDead
	}

	func (j *Job) CanTransitionTo(newStatus JobStatus) (bool){
		switch j.Status{
		case StatusPending:
        return newStatus == StatusInProgress
    case StatusInProgress:
        return newStatus == StatusSucceeded || newStatus == StatusRetrying || newStatus == StatusDead
    case StatusRetrying:
        return newStatus == StatusPending 
    case StatusSucceeded, StatusDead:
        return false 
    default:
        return false
    }
	}

	func (j *Job) ShouldRetry() bool{
		return j.Attempts<j.MaxAttempts && !j.IsTerminal()
	}

	//future improvements to be done
	//right now anyone can do j.Status=Succeeded
	//that needs to be stopped

	//that can be a StatusValidation function for sanity checking in database to make sure everything is right


package jobs

import "backup-forge-orchestrator/internal/db"

var activeStates = []string{db.JobQueued, db.JobClaimed, db.JobPreparing, db.JobExporting, db.JobUploading, db.JobVerifying}

var transitions = map[string]map[string]bool{
	db.JobQueued:    {db.JobClaimed: true, db.JobCancelled: true},
	db.JobClaimed:   {db.JobPreparing: true, db.JobFailed: true, db.JobCancelled: true, db.JobExpired: true},
	db.JobPreparing: {db.JobExporting: true, db.JobFailed: true, db.JobCancelled: true, db.JobExpired: true},
	db.JobExporting: {db.JobUploading: true, db.JobFailed: true, db.JobCancelled: true, db.JobExpired: true},
	db.JobUploading: {db.JobVerifying: true, db.JobCompleted: true, db.JobFailed: true, db.JobCancelled: true, db.JobExpired: true},
	db.JobVerifying: {db.JobCompleted: true, db.JobFailed: true, db.JobCancelled: true, db.JobExpired: true},
}

func ActiveStates() []string { return activeStates }

func CanTransition(from, to string) bool {
	return transitions[from][to]
}

func IsTerminal(status string) bool {
	switch status {
	case db.JobCompleted, db.JobFailed, db.JobCancelled, db.JobExpired:
		return true
	default:
		return false
	}
}

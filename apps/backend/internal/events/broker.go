package events

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"backup-forge-orchestrator/internal/db"
)

type Event struct {
	Type string    `json:"type"`
	Data any       `json:"data"`
	Time time.Time `json:"time"`
}

type Broker struct {
	mu      sync.Mutex
	clients map[chan Event]string
}

func NewBroker() *Broker {
	return &Broker{clients: map[chan Event]string{}}
}

func (b *Broker) Publish(eventType string, data any) {
	ev := Event{Type: eventType, Data: data, Time: time.Now().UTC()}
	b.mu.Lock()
	defer b.mu.Unlock()
	log.Printf("[events]\n  action  : publish\n  type    : %s\n  clients : %d", eventType, len(b.clients))
	for ch := range b.clients {
		select {
		case ch <- ev:
		default:
		}
	}
}

func (b *Broker) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b.ServeHTTPForRole(w, r, "")
}

func (b *Broker) ServeHTTPForRole(w http.ResponseWriter, r *http.Request, role string) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	rc := http.NewResponseController(w)
	extendWriteDeadline := func() {
		_ = rc.SetWriteDeadline(time.Now().Add(30 * time.Second))
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	ch := make(chan Event, 32)
	b.mu.Lock()
	b.clients[ch] = role
	clientCount := len(b.clients)
	b.mu.Unlock()
	log.Printf("[events]\n  action  : client.connected\n  path    : %s\n  origin  : %s\n  remote  : %s\n  clients : %d", r.URL.Path, r.Header.Get("Origin"), r.RemoteAddr, clientCount)
	extendWriteDeadline()
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, ": connected\n\n")
	flusher.Flush()
	defer func() {
		b.mu.Lock()
		delete(b.clients, ch)
		clientCount := len(b.clients)
		b.mu.Unlock()
		close(ch)
		log.Printf("[events]\n  action  : client.disconnected\n  path    : %s\n  remote  : %s\n  clients : %d", r.URL.Path, r.RemoteAddr, clientCount)
	}()
	for {
		select {
		case <-r.Context().Done():
			return
		case ev := <-ch:
			data, ok := eventDataForRole(ev.Type, ev.Data, role)
			if !ok {
				continue
			}
			payload, _ := json.Marshal(data)
			extendWriteDeadline()
			fmt.Fprintf(w, "event: %s\n", ev.Type)
			fmt.Fprintf(w, "data: %s\n\n", payload)
			flusher.Flush()
		case <-time.After(25 * time.Second):
			extendWriteDeadline()
			fmt.Fprint(w, ": keepalive\n\n")
			flusher.Flush()
			log.Printf("[events]\n  action  : keepalive\n  remote  : %s", r.RemoteAddr)
		}
	}
}

func eventDataForRole(eventType string, data any, role string) (any, bool) {
	switch eventType {
	case "backup_job.created",
		"backup_job.updated",
		"backup_job.started",
		"backup_job.uploading",
		"backup_job.verifying",
		"backup_job.completed",
		"backup_job.failed",
		"backup_job.cancelled",
		"backup_job.expired":
		return backupJobEventDTO(data, role), true
	case "backup_job.progress":
		return progressEventDTO(data), true
	case "backup_job.log":
		return jobLogEventDTO(data), true
	case "artifact.created":
		return artifactEventDTO(data), true
	case "notification.created":
		if role != db.RoleAdmin && role != db.RoleOperator {
			return nil, false
		}
		return notificationEventDTO(data), true
	default:
		return data, true
	}
}

type backupJobDTO struct {
	ID           string     `json:"ID"`
	DeploymentID string     `json:"DeploymentID"`
	PolicyID     *string    `json:"PolicyID,omitempty"`
	Source       string     `json:"Source"`
	Status       string     `json:"Status"`
	Attempt      int        `json:"Attempt"`
	MaxAttempts  int        `json:"MaxAttempts"`
	ErrorMessage *string    `json:"ErrorMessage,omitempty"`
	StartedAt    *time.Time `json:"StartedAt,omitempty"`
	FinishedAt   *time.Time `json:"FinishedAt,omitempty"`
	CreatedAt    time.Time  `json:"CreatedAt"`
	UpdatedAt    time.Time  `json:"UpdatedAt"`
	Artifacts    []any      `json:"Artifacts,omitempty"`
}

func backupJobEventDTO(data any, role string) any {
	job, ok := data.(db.BackupJob)
	if !ok {
		return data
	}
	dto := backupJobDTO{
		ID:           job.ID,
		DeploymentID: job.DeploymentID,
		PolicyID:     job.PolicyID,
		Source:       job.Source,
		Status:       job.Status,
		Attempt:      job.Attempt,
		MaxAttempts:  job.MaxAttempts,
		StartedAt:    job.StartedAt,
		FinishedAt:   job.FinishedAt,
		CreatedAt:    job.CreatedAt,
		UpdatedAt:    job.UpdatedAt,
		Artifacts:    []any{},
	}
	if role == db.RoleAdmin || role == db.RoleOperator {
		dto.ErrorMessage = job.ErrorMessage
	}
	return dto
}

func progressEventDTO(data any) any {
	payload, ok := data.(map[string]any)
	if !ok {
		return data
	}
	dto := map[string]any{}
	for _, key := range []string{"job_id", "status", "updated_at", "message"} {
		if value, exists := payload[key]; exists {
			dto[key] = value
		}
	}
	return dto
}

type jobLogDTO struct {
	ID        string    `json:"ID"`
	JobID     string    `json:"JobID"`
	Level     string    `json:"Level"`
	Message   string    `json:"Message"`
	CreatedAt time.Time `json:"CreatedAt"`
}

func jobLogEventDTO(data any) any {
	entry, ok := data.(db.JobLog)
	if !ok {
		return data
	}
	return jobLogDTO{ID: entry.ID, JobID: entry.JobID, Level: entry.Level, Message: entry.Message, CreatedAt: entry.CreatedAt}
}

type artifactDTO struct {
	ID           string    `json:"ID"`
	JobID        string    `json:"JobID"`
	ArtifactType string    `json:"ArtifactType"`
	Provider     string    `json:"Provider"`
	SizeBytes    int64     `json:"SizeBytes"`
	SHA256       string    `json:"SHA256"`
	ContentType  string    `json:"ContentType"`
	CreatedAt    time.Time `json:"CreatedAt"`
}

func artifactEventDTO(data any) any {
	artifact, ok := data.(db.BackupArtifact)
	if !ok {
		return data
	}
	return artifactDTO{
		ID:           artifact.ID,
		JobID:        artifact.JobID,
		ArtifactType: artifact.ArtifactType,
		Provider:     artifact.Provider,
		SizeBytes:    artifact.SizeBytes,
		SHA256:       artifact.SHA256,
		ContentType:  artifact.ContentType,
		CreatedAt:    artifact.CreatedAt,
	}
}

type notificationDTO struct {
	ID        string    `json:"ID"`
	Type      string    `json:"Type"`
	Status    string    `json:"Status"`
	Recipient string    `json:"Recipient"`
	Subject   string    `json:"Subject"`
	CreatedAt time.Time `json:"CreatedAt"`
}

func notificationEventDTO(data any) any {
	notification, ok := data.(db.NotificationEvent)
	if !ok {
		return data
	}
	return notificationDTO{
		ID:        notification.ID,
		Type:      notification.Type,
		Status:    notification.Status,
		Recipient: notification.Recipient,
		Subject:   notification.Subject,
		CreatedAt: notification.CreatedAt,
	}
}

package github

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/k1ngalph0x/argus/internal/event"
	"github.com/k1ngalph0x/argus/internal/project"
)

type Connector struct {
	publisher     event.Publisher
	projects            *project.Store
	webhookSecret string 
}

func New(pub event.Publisher, webhookSecret string, projects *project.Store) *Connector {
	return &Connector{
		publisher:     pub,
		webhookSecret: webhookSecret,
		projects: projects,
	}
}

type pullRequestPayload struct {
	Action      string `json:"action"` // "opened", "closed", "merged"
	Number      int    `json:"number"`
	PullRequest struct {
		Number   int       `json:"number"`
		Title    string    `json:"title"`
		Merged   bool      `json:"merged"`
		MergedAt time.Time `json:"merged_at"`
		Body     string    `json:"body"`
		HTMLURL  string    `json:"html_url"`
		Head     struct {
			Ref string `json:"ref"`
			SHA string `json:"sha"`
		} `json:"head"`
		Base struct {
			Ref string `json:"ref"`
		} `json:"base"`
		ChangedFiles int `json:"changed_files"`
		Additions    int `json:"additions"`
		Deletions    int `json:"deletions"`
	} `json:"pull_request"`
	Repository struct {
		Name     string `json:"name"`
		FullName string `json:"full_name"`
	} `json:"repository"`
}


type pushPayload struct {
	Ref     string `json:"ref"` 
	After   string `json:"after"`
	Commits []struct {
		ID        string    `json:"id"`
		Message   string    `json:"message"`
		Timestamp time.Time `json:"timestamp"`
		Added     []string  `json:"added"`
		Modified  []string  `json:"modified"`
		Removed   []string  `json:"removed"`
		URL       string    `json:"url"`
	} `json:"commits"`
	Repository struct {
		Name     string `json:"name"`
		FullName string `json:"full_name"`
	} `json:"repository"`
}

func (c *Connector) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "read body: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if c.webhookSecret != "" {
		sig := r.Header.Get("X-Hub-Signature-256")
		if !c.verifySignature(body, sig) {
			http.Error(w, "invalid signature", http.StatusUnauthorized)
			return
		}
	}

	eventType := r.Header.Get("X-GitHub-Event")
	ctx := r.Context()
	projectID := project.FromContext(r.Context())

	switch eventType {
	case "pull_request":
		var payload pullRequestPayload
		if err := json.Unmarshal(body, &payload); err != nil {
			http.Error(w, "parse: "+err.Error(), http.StatusBadRequest)
			return
		}
	
		if payload.Action == "closed" && payload.PullRequest.Merged {
			//evt := c.prToEvent(payload)
			evt := c.prToEvent(payload, projectID)
			if err := c.publisher.Publish(ctx, evt); err != nil {
				fmt.Printf("publish error: %v\n", err)
			}
		}

	case "push":
		var payload pushPayload
		if err := json.Unmarshal(body, &payload); err != nil {
			http.Error(w, "parse: "+err.Error(), http.StatusBadRequest)
			return
		}

		if !isMainBranch(payload.Ref) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		for _, commit := range payload.Commits {
			evt := c.commitToEvent(payload, commit, projectID)
			if err := c.publisher.Publish(ctx, evt); err != nil {
				fmt.Printf("publish error: %v\n", err)
			}
		}

	case "ping":
		w.WriteHeader(http.StatusOK)
		return

	default:
	}

	w.WriteHeader(http.StatusNoContent)
}

func (c *Connector) prToEvent(p pullRequestPayload, projectID string) event.IncidentEvent {
	service := serviceFromRepo(p.Repository.Name)

	diffSummary := truncate(p.PullRequest.Body, 500)
	if diffSummary == "" {
		diffSummary = fmt.Sprintf(
			"Merged PR #%d: %s. %d files, +%d/-%d lines.",
			p.PullRequest.Number, p.PullRequest.Title,
			p.PullRequest.ChangedFiles, p.PullRequest.Additions, p.PullRequest.Deletions,
		)
	}

  	return event.IncidentEvent{
        EventID:    uuid.NewString(),
		ProjectID: 	projectID,
        Type:       event.TypeDeploy,
        Service:    service,
        Source:     event.SourceGitHub,
        Timestamp: p.PullRequest.MergedAt.UTC(),
        IngestedAt: time.Now().UTC(),
        Payload: map[string]interface{}{
            "pr_number":     p.PullRequest.Number,
            "title":         p.PullRequest.Title,
            "diff_summary":  diffSummary,
            "sha":           p.PullRequest.Head.SHA,
            "url":           p.PullRequest.HTMLURL,
            "changed_files": p.PullRequest.ChangedFiles,
            "additions":     p.PullRequest.Additions,
            "deletions":     p.PullRequest.Deletions,
            "repository":    p.Repository.FullName,
            "merged_at": p.PullRequest.MergedAt.UTC(),
        },
    }
}

func (c *Connector) commitToEvent(p pushPayload, commit struct {
	ID        string    `json:"id"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
	Added     []string  `json:"added"`
	Modified  []string  `json:"modified"`
	Removed   []string  `json:"removed"`
	URL       string    `json:"url"`
}, projectID string,
) event.IncidentEvent {
	service := serviceFromRepo(p.Repository.Name)
	filesChanged := len(commit.Added) + len(commit.Modified) + len(commit.Removed)
	allFiles := append(append(commit.Added, commit.Modified...), commit.Removed...)

 return event.IncidentEvent{
        EventID:    uuid.NewString(),
		ProjectID: 	projectID,
        Type:       event.TypeDeploy,
        Service:    service,
        Source:     event.SourceGitHub,
        Timestamp: commit.Timestamp.UTC(),
        IngestedAt: time.Now().UTC(),
        Payload: map[string]interface{}{
            "sha":           commit.ID,
            "title":         firstLine(commit.Message),
            "diff_summary":  truncate(commit.Message, 500),
            "url":           commit.URL,
            "changed_files": filesChanged,
            "files":         allFiles,
            "repository":    p.Repository.FullName,
            "direct_push":   true,
        },
    }
}

func (c *Connector) verifySignature(body []byte, signature string) bool {
	if !strings.HasPrefix(signature, "sha256=") {
		return false
	}
	expected := signature[7:]
	mac := hmac.New(sha256.New, []byte(c.webhookSecret))
	mac.Write(body)
	actual := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(actual))
}

func serviceFromRepo(repoName string) string {
    return strings.ToLower(repoName)
}

func isMainBranch(ref string) bool {
	return ref == "refs/heads/main" || ref == "refs/heads/master"
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

func firstLine(s string) string {
	if idx := strings.Index(s, "\n"); idx > 0 {
		return s[:idx]
	}
	return s
}

func (c *Connector) ListenAndServe(ctx context.Context, addr string) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/webhooks/github", c.ServeHTTP)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	srv := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	fmt.Printf("github connector listening on %s\n", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}
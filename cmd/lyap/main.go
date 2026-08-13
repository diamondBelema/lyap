package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/diamondBelema/lyap/internal/index"
	"github.com/diamondBelema/lyap/internal/store"
	"github.com/diamondBelema/lyap/internal/tagger"
	"github.com/diamondBelema/lyap/internal/vectorize"
	"github.com/diamondBelema/lyap/tui"
	"github.com/diamondBelema/lyap/web"
)

func main() {
	// CLI flags
	vaultPath := flag.String("vault", defaultVaultPath(), "path to the notes vault directory")
	webMode := flag.Bool("web", false, "start the web UI")
	port := flag.Int("port", 8080, "web server port")
	VectorProvider := flag.String("vectorizer", "tfidf", "embedding provider: sidecar, api, tfidf")
	taggerProvider := flag.String("tagger", "none", "tag extraction provider: groq, openrouter, openai, ollama, none")
	taggerKey := flag.String("tagger-key", "", "API key for tag extraction (or set TAGGER_KEY env)")
	taggerModel := flag.String("tagger-model", "", "model for tag extraction (provider default if empty)")
	flag.Parse()

	// Ensure vault directory exists
	if err := os.MkdirAll(*vaultPath, 0755); err != nil {
		log.Fatalf("failed to create vault: %v", err)
	}

	// Initialize store
	dbPath := filepath.Join(index.DataDir(), "lyap.db")
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		log.Fatalf("failed to create data dir: %v", err)
	}

	st, err := store.Open(dbPath)
	if err != nil {
		log.Fatalf("failed to open store: %v", err)
	}
	defer st.Close()

	// Initialize vectorizer
	ctx := context.Background()
	vect, err := vectorize.New(ctx, vectorize.Config{
		Provider: *VectorProvider,
		TFIDFDim: 384,
	})
	if err != nil {
		log.Fatalf("failed to create vectorizer: %v", err)
	}

	// Initialize tagger
	taggerCfg := tagger.DefaultConfig(*taggerProvider)
	if *taggerKey != "" {
		taggerCfg.APIKey = *taggerKey
	} else if envKey := os.Getenv("TAGGER_KEY"); envKey != "" {
		taggerCfg.APIKey = envKey
	}
	if *taggerModel != "" {
		taggerCfg.Model = *taggerModel
	}
	tags := tagger.NewFromConfig(taggerCfg)

	// Initialize index
	cfg := index.DefaultConfig(*vaultPath)
	idx, err := index.New(cfg, st, vect, tags)
	if err != nil {
		log.Fatalf("failed to create index: %v", err)
	}

	// Start file watcher
	watcher, err := index.NewWatcher(idx)
	if err != nil {
		log.Fatalf("failed to start watcher: %v", err)
	}
	defer watcher.Close()

	// Full reindex on first run
	if idx.Len() == 0 {
		log.Println("empty vault, running initial reindex...")
		if err := watcher.ReindexAll(); err != nil {
			log.Printf("reindex failed: %v", err)
		}
	}

	log.Printf("lyap ready — vault: %s, notes: %d, vectorizer: %s, tagger: %s", *vaultPath, idx.Len(), *VectorProvider, *taggerProvider)

	// Handle mode
	if *webMode {
		srv := web.NewServer(cfg, idx, watcher)
		addr := fmt.Sprintf(":%d", *port)
		log.Printf("web UI at http://localhost%s", addr)
		if err := http.ListenAndServe(addr, srv); err != nil {
			log.Fatalf("web server error: %v", err)
		}
	} else {
		// Start TUI
		m := tui.New(cfg, idx, watcher)
		p := tea.NewProgram(m, tea.WithAltScreen())
		if _, err := p.Run(); err != nil {
			log.Fatalf("TUI error: %v", err)
		}
	}
}

func defaultVaultPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".lyap", "vault")
}

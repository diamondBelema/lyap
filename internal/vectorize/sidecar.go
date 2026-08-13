//go:build !nosidecar

package vectorize

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

// Sidecar implements Vectorizer by delegating to a Rust sidecar process
// running fastembed-rs with all-MiniLM-L6-v2.
type Sidecar struct {
	binPath  string
	modelDir string
	port     int
	cmd      *exec.Cmd
	client   *http.Client
}

// NewSidecar creates a sidecar vectorizer.
// It expects the binary and model weights to already be cached locally
// (use EnsureSidecar for first-run download).
func NewSidecar(binPath, modelDir string) (*Sidecar, error) {
	s := &Sidecar{
		binPath:  binPath,
		modelDir: modelDir,
		client:   &http.Client{Timeout: 30 * time.Second},
	}
	if err := s.start(); err != nil {
		return nil, fmt.Errorf("sidecar: %w", err)
	}
	return s, nil
}

func (s *Sidecar) Dim() int { return 384 } // all-MiniLM-L6-v2 output dim

func (s *Sidecar) Vectorize(text string) ([]float64, error) {
	body, err := json.Marshal(map[string]string{"text": text})
	if err != nil {
		return nil, err
	}

	resp, err := s.client.Post(
		fmt.Sprintf("http://127.0.0.1:%d/embed", s.port),
		"application/json",
		bytes.NewReader(body),
	)
	if err != nil {
		// Sidecar might have died — try respawning once.
		if s.start() != nil {
			return nil, fmt.Errorf("sidecar: respawn failed: %w", err)
		}
		resp, err = s.client.Post(
			fmt.Sprintf("http://127.0.0.1:%d/embed", s.port),
			"application/json",
			bytes.NewReader(body),
		)
		if err != nil {
			return nil, fmt.Errorf("sidecar: retry failed: %w", err)
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		data, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("sidecar: status %d: %s", resp.StatusCode, data)
	}

	var result struct {
		Vector []float64 `json:"vector"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("sidecar: decode: %w", err)
	}
	return result.Vector, nil
}

// start launches the sidecar process and waits for it to bind a port.
func (s *Sidecar) start() error {
	s.cmd = exec.Command(s.binPath, "--model-dir", s.modelDir)
	stdout, err := s.cmd.StdoutPipe()
	if err != nil {
		return err
	}
	s.cmd.Stderr = nil // discard stderr for now

	if err := s.cmd.Start(); err != nil {
		return err
	}

	// Read port from sidecar stdout (it prints the port on startup).
	var port int
	n, err := fmt.Fscan(stdout, &port)
	if err != nil || n != 0 {
		// Sidecar prints "PORT:<port>" — parse that.
		buf := make([]byte, 64)
		total := 0
		for total < len(buf) {
			nn, readErr := stdout.Read(buf[total:])
			total += nn
			if readErr != nil {
				break
			}
			// Look for PORT: prefix
			for i := 0; i < total-5; i++ {
				if string(buf[i:i+5]) == "PORT:" {
					fmt.Sscanf(string(buf[i+5:total]), "%d", &port)
					break
				}
			}
			if port > 0 {
				break
			}
		}
	}

	if port <= 0 {
		s.cmd.Process.Kill()
		return fmt.Errorf("sidecar: could not read port from stdout")
	}
	s.port = port

	// Health-check loop — wait for sidecar to be ready.
	for i := 0; i < 50; i++ {
		time.Sleep(100 * time.Millisecond)
		resp, err := s.client.Get(fmt.Sprintf("http://127.0.0.1:%d/health", s.port))
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
	}

	s.cmd.Process.Kill()
	return fmt.Errorf("sidecar: health check timed out")
}

// Kill stops the sidecar process.
func (s *Sidecar) Kill() {
	if s.cmd != nil && s.cmd.Process != nil {
		s.cmd.Process.Kill()
	}
}

// SidecarPaths returns the expected paths for the sidecar binary and model
// directory for the current OS/arch.
func SidecarPaths(baseDir string) (binDir, modelDir, binPath string) {
	goos := runtime.GOOS
	goarch := runtime.GOARCH
	ext := ""
	if goos == "windows" {
		ext = ".exe"
	}
	binDir = filepath.Join(baseDir, "bin")
	binPath = filepath.Join(binDir, fmt.Sprintf("lyap-sidecar-%s-%s%s", goos, goarch, ext))
	modelDir = filepath.Join(baseDir, "models", "all-MiniLM-L6-v2")
	return
}

// EnsureSidecar checks if the sidecar binary and model weights exist locally,
// and downloads them if not.
func EnsureSidecar(ctx context.Context, baseDir string) (binPath, modelDir string, err error) {
	binDir, mdlDir, binP := SidecarPaths(baseDir)
	modelDir = mdlDir
	binPath = binP

	// Check if binary exists
	if _, statErr := os.Stat(binPath); os.IsNotExist(statErr) {
		// Download binary from GitHub Releases
		if err = downloadBinary(ctx, binDir, binPath); err != nil {
			return
		}
	}

	// Check if model weights exist
	modelFile := filepath.Join(modelDir, "model_qint8_avx512_vnni.onnx")
	tokenizerFile := filepath.Join(modelDir, "tokenizer.json")
	if _, statErr := os.Stat(modelFile); os.IsNotExist(statErr) {
		if _, statErr2 := os.Stat(tokenizerFile); os.IsNotExist(statErr2) {
			// Download model weights from Hugging Face
			if err = downloadModel(ctx, modelDir); err != nil {
				return
			}
		}
	}

	return
}

func downloadBinary(ctx context.Context, dir, targetPath string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("sidecar: mkdir: %w", err)
	}

	goos := runtime.GOOS
	goarch := runtime.GOARCH
	ext := ""
	if goos == "windows" {
		ext = ".exe"
	}

	// Try to get the version from the binary name or use "latest"
	version := "latest"
	url := fmt.Sprintf("https://github.com/diamondBelema/lyap/releases/download/%s/lyap-sidecar-%s-%s%s",
		version, goos, goarch, ext)

	fmt.Printf("downloading sidecar binary from %s...\n", url)

	if err := downloadFile(ctx, url, targetPath); err != nil {
		return fmt.Errorf("sidecar: download binary: %w", err)
	}

	// Make executable
	if err := os.Chmod(targetPath, 0755); err != nil {
		return fmt.Errorf("sidecar: chmod: %w", err)
	}

	return nil
}

func downloadModel(ctx context.Context, dir string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("sidecar: mkdir: %w", err)
	}

	baseURL := "https://huggingface.co/sentence-transformers/all-MiniLM-L6-v2/resolve/main"

	files := []struct {
		name string
		url  string
	}{
		{"model_qint8_avx512_vnni.onnx", baseURL + "/onnx/model_qint8_avx512_vnni.onnx"},
		{"tokenizer.json", baseURL + "/tokenizer.json"},
		{"tokenizer_config.json", baseURL + "/tokenizer_config.json"},
	}

	for _, f := range files {
		target := filepath.Join(dir, f.name)
		if _, err := os.Stat(target); err == nil {
			continue // already exists
		}

		fmt.Printf("downloading %s...\n", f.name)
		if err := downloadFile(ctx, f.url, target); err != nil {
			return fmt.Errorf("sidecar: download model: %w", err)
		}
	}

	return nil
}

func downloadFile(ctx context.Context, url, targetPath string) error {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed: status %d", resp.StatusCode)
	}

	// Write to temp file first, then rename (atomic)
	tmpPath := targetPath + ".tmp"
	f, err := os.Create(tmpPath)
	if err != nil {
		return err
	}
	defer func() {
		f.Close()
		os.Remove(tmpPath) // cleanup on failure
	}()

	if _, err := io.Copy(f, resp.Body); err != nil {
		return err
	}

	if err := f.Close(); err != nil {
		return err
	}

	return os.Rename(tmpPath, targetPath)
}

//go:build !nosidecar

package vectorize

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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
	if _, statErr := exec.LookPath(binPath); statErr != nil {
		// Download binary from GitHub Releases
		if err = downloadBinary(ctx, binDir, binPath); err != nil {
			return
		}
	}

	// Check if model weights exist
	if _, statErr := exec.LookPath(filepath.Join(modelDir, "model.onnx")); statErr != nil {
		if _, statErr2 := exec.LookPath(filepath.Join(modelDir, "tokenizer.json")); statErr2 != nil {
			// Download model weights from Hugging Face
			if err = downloadModel(ctx, modelDir); err != nil {
				return
			}
		}
	}

	return
}

func downloadBinary(ctx context.Context, dir, targetPath string) error {
	// TODO: implement GitHub Releases download
	// URL pattern: https://github.com/diamondBelema/lyap/releases/download/v{version}/lyap-sidecar-{os}-{arch}
	return fmt.Errorf("sidecar binary not found at %s — download not yet implemented", targetPath)
}

func downloadModel(ctx context.Context, dir string) error {
	// TODO: implement Hugging Face download
	// URL: https://huggingface.co/sentence-transformers/all-MiniLM-L6-v2/resolve/main/onnx/model_qint8_avx512_vnni.onnx
	// + tokenizer.json + tokenizer_config.json
	return fmt.Errorf("model weights not found at %s — download not yet implemented", dir)
}

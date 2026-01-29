package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type SubmissionMsg struct {
	ID        string   `json:"id"`
	StudentID string   `json:"student_id"`
	Path      string   `json:"path"`
	Language  string   `json:"language"`
	BuildCmd  string   `json:"build_cmd"`
	TestCmd   string   `json:"test_cmd"`
	RunCmd    string   `json:"run_cmd"`
	Health    string   `json:"health"`
	Ports     []int    `json:"ports"`
	Timeout   int      `json:"timeout"`
}

func findJar(root string) (string, error) {
	var found string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if strings.HasSuffix(path, ".jar") {
			found = path
			return filepath.SkipDir
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if found == "" {
		return "", os.ErrNotExist
	}
	return found, nil
}

func copyFile(src, dst string) error {
	sf, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sf.Close()

df, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer df.Close()

	_, err = io.Copy(df, sf)
	return err
}

func runContainerWithJar(runDir string) (string, int, error) {
	cmd := exec.Command("docker", "run", "-d", "-P", "--security-opt", "no-new-privileges", "--cap-drop", "ALL", "--read-only", "--tmpfs", "/tmp:rw", "--pids-limit", "64", "--memory", "512m", "--cpus", "0.5", "-v", runDir+":/app:ro", "openjdk:17-slim", "java", "-jar", "/app/app.jar")
	out, err := cmd.Output()
	if err != nil {
		return "", 0, err
	}
	cid := strings.TrimSpace(string(out))

	portCmd := exec.Command("docker", "inspect", "--format", "{{(index (index .NetworkSettings.Ports \"8080/tcp\") 0).HostPort}}", cid)
	out2, err := portCmd.Output()
	if err != nil {
		return cid, 0, nil
	}
	pstr := strings.TrimSpace(string(out2))
	if pstr == "" { return cid, 0, nil }
	p, err := strconv.Atoi(pstr)
	if err != nil { return cid, 0, nil }
	return cid, p, nil
}

func healthCheck(port int, timeoutSec int) bool {
	if port == 0 { return false }
	url := fmt.Sprintf("http://localhost:%d/actuator/health", port)
	client := http.Client{Timeout: 2 * time.Second}
	deadline := time.Now().Add(time.Duration(timeoutSec) * time.Second)
	for time.Now().Before(deadline) {
		resp, err := client.Get(url)
		if err == nil && resp.StatusCode == 200 {
			return true
		}
		time.Sleep(1 * time.Second)
	}
	return false
}

func stopContainer(cid string) {
	exec.Command("docker", "stop", cid).Run()
}

func runCommandInContainer(lang, runDir, cmd string) error {
	image := ""
	switch lang {
	case "java": image = "maven:3.9.4-eclipse-temurin-17"
	case "node": image = "node:18"
	case "python": image = "python:3.11"
	case "go": image = "golang:1.20"
	default: image = "alpine:3.18"
	}
	full := fmt.Sprintf("docker run --rm -v %s:/work -w /work %s sh -lc \"%s\"", runDir, image, cmd)
	log.Println("exec: ", full)
	c := exec.Command("bash", "-lc", full)
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	return c.Run()
}

func runContainerWithCmd(runDir, lang, cmd string) (string, int, error) {
	image := ""
	switch lang {
	case "java": image = "openjdk:17-slim"
	case "node": image = "node:18"
	case "python": image = "python:3.11"
	case "go": image = "alpine:3.18"
	default: image = "alpine:3.18"
	}
	// run detached
	full := fmt.Sprintf("docker run -d -P --security-opt no-new-privileges --cap-drop ALL --read-only --tmpfs /tmp:rw --pids-limit 64 --memory 512m --cpus 0.5 -v %s:/app %s sh -lc \"%s\"", runDir, image, cmd)
	out, err := exec.Command("bash", "-lc", full).Output()
	if err != nil {
		return "", 0, err
	}
	cid := strings.TrimSpace(string(out))
	portCmd := exec.Command("bash", "-lc", fmt.Sprintf("docker inspect --format '{{(index (index .NetworkSettings.Ports \"8080/tcp\") 0).HostPort}}' %s", cid))
	out2, err := portCmd.Output()
	if err != nil {
		return cid, 0, nil
	}
	pstr := strings.TrimSpace(string(out2))
	if pstr == "" { return cid, 0, nil }
	p, err := strconv.Atoi(pstr)
	if err != nil { return cid, 0, nil }
	return cid, p, nil
}

func main() {
	brokersEnv := os.Getenv("KAFKA_BOOTSTRAP")
	brokers := []string{}
	if brokersEnv == "" {
		brokers = []string{"localhost:9092"}
	} else {
		brokers = []string{brokersEnv}
	}

	topic := os.Getenv("FAST_TOPIC")
	if topic == "" { topic = "fast-submissions" }

	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokers,
		Topic:    topic,
		GroupID:  "fast-worker-group",
		MinBytes: 10e3, // 10KB
		MaxBytes: 10e6, // 10MB
	})
	defer r.Close()

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	// Prometheus metrics
	jobsProcessed := prometheus.NewCounter(prometheus.CounterOpts{Name: "grader_jobs_processed_total", Help: "Total processed jobs"})
	jobsFailed := prometheus.NewCounter(prometheus.CounterOpts{Name: "grader_jobs_failed_total", Help: "Total failed jobs"})
	prometheus.MustRegister(jobsProcessed, jobsFailed)

	// start metrics server
	go func() {
		http.Handle("/metrics", promhttp.Handler())
		log.Println("metrics: listening on :9090")
		if err := http.ListenAndServe(":9090", nil); err != nil {
			log.Println("metrics server error", err)
		}
	}()

	log.Println("fast-worker started")
	for {
		m, err := r.ReadMessage(ctx)
		if err != nil {
			log.Println("read error", err)
			break
		}
		var msg SubmissionMsg
		if err := json.Unmarshal(m.Value, &msg); err != nil {
			log.Println("bad message", err)
			continue
		}
		log.Println("processing", msg.ID)

		// determine language and commands
		lang := msg.Language
		if lang == "" {
			// quick detection fallback
			if j, err := findJar(msg.Path); err == nil && j != "" { lang = "java" }
		}

		runDir := filepath.Join("/work", msg.ID)
		os.MkdirAll(runDir, 0755)

		// copy submission into work dir
		copyDir := func(src, dst string) error {
			return exec.Command("bash", "-lc", fmt.Sprintf("cp -r %s/* %s/", src, dst)).Run()
		}
		if err := copyDir(msg.Path, runDir); err != nil {
			log.Println("copy failed", err)
			jobsFailed.Inc()
			continue
		}

		// set default commands per language if not provided
		buildCmd := msg.BuildCmd
		testCmd := msg.TestCmd
		runCmd := msg.RunCmd
		if buildCmd == "" {
			switch lang {
			case "java":
				// prefer mvnw if present
				if _, err := os.Stat(filepath.Join(msg.Path, "mvnw")); err == nil { buildCmd = "./mvnw -B -DskipTests=false verify" } else { buildCmd = "mvn -B -DskipTests=false verify" }
			case "node": buildCmd = "npm install"
			case "python": buildCmd = "pip install -r requirements.txt"
			case "go": buildCmd = "go test ./..."
			}
		}
		if runCmd == "" {
			switch lang {
			case "java": runCmd = "java -jar target/*.jar"
			case "node": runCmd = "npm start"
			case "python": runCmd = "python main.py"
			case "go": runCmd = "./app || go run ."
			}
		}

		// run build if present
		if buildCmd != "" {
			log.Println("running build:", buildCmd)
			err := runCommandInContainer(lang, runDir, buildCmd)
			if err != nil {
				log.Println("build failed", err)
				jobsFailed.Inc()
				os.RemoveAll(runDir)
				continue
			}
		}

		// run tests if provided
		if testCmd != "" {
			log.Println("running tests:", testCmd)
			err := runCommandInContainer(lang, runDir, testCmd)
			if err != nil {
				log.Println("tests failed", err)
				jobsFailed.Inc()
				os.RemoveAll(runDir)
				continue
			}
		}

		// now run the app in a detached container
		cid, port, err := runContainerWithCmd(runDir, lang, runCmd)
		if err != nil {
			log.Println("container start failed", err)
			jobsFailed.Inc()
			os.RemoveAll(runDir)
			continue
		}
		log.Println("started container", cid, "port", port)

		ok := healthCheck(port, 30)
		if ok {
			log.Println(msg.ID, "passed smoke test")
			jobsProcessed.Inc()
		} else {
			log.Println(msg.ID, "failed smoke test")
			jobsFailed.Inc()
		}

		stopContainer(cid)
		os.RemoveAll(runDir)
	}
}

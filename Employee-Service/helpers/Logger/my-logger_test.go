package MyLogger

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"
)

// New() caches its first logger, so tests build the struct directly to get an independent one
func newBufferLogger(level Level) (*Logger, *bytes.Buffer) {
	buffer := &bytes.Buffer{}
	return &Logger{out: buffer, minSeverityLevel: level}, buffer
}

func readLogs(t *testing.T, r io.Reader) []Log {
	t.Helper()
	logs := []Log{}
	decoder := json.NewDecoder(r)
	for {
		var l Log
		err := decoder.Decode(&l)
		if errors.Is(err, io.EOF) {
			return logs
		}
		if err != nil {
			t.Fatalf("log is not JSON: %v", err)
		}
		logs = append(logs, l)
	}
}

func TestLogger_Content(t *testing.T) {
	logger, buffer := newBufferLogger(LevelInfo)
	logger.PrintInfo("hello", map[string]string{"location": "here"})
	logger.PrintError("boom", nil)

	logs := readLogs(t, buffer)
	if len(logs) != 2 {
		t.Fatalf("got %d logs, want 2", len(logs))
	}
	info, failure := logs[0], logs[1]
	if info.Level != "Info" || info.Message != "hello" || info.Properties["location"] != "here" {
		t.Errorf("wrong info log: %+v", info)
	}
	if _, err := time.Parse(time.RFC3339, info.Time); err != nil {
		t.Errorf("time is not RFC3339: %v", err)
	}
	if info.Trace != "" {
		t.Error("info log must not have a stack trace")
	}
	if failure.Level != "Error" || failure.Message != "boom" {
		t.Errorf("wrong error log: %+v", failure)
	}
	if !strings.Contains(failure.Trace, "TestLogger_Content") {
		t.Error("stack trace of the error log does not show the caller")
	}
}

func TestLogger_IgnoresLogsBelowMinLevel(t *testing.T) {
	logger, buffer := newBufferLogger(LevelError)
	logger.PrintInfo("ignored", nil)
	if buffer.Len() != 0 {
		t.Errorf("info log was written: %s", buffer)
	}
	logger.PrintError("written", nil)
	if buffer.Len() == 0 {
		t.Error("error log was not written")
	}
}

func TestLogger_ConcurrentUse(t *testing.T) {
	logger, buffer := newBufferLogger(LevelInfo)
	const n = 100
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			logger.PrintInfo("hello", nil)
		}()
	}
	wg.Wait()
	if got := len(readLogs(t, buffer)); got != n {
		t.Errorf("got %d logs, want %d", got, n)
	}
}

// PrintFatal exits the process, so it runs in a child process
func TestLogger_PrintFatalExits(t *testing.T) {
	if os.Getenv("TEST_PRINT_FATAL") == "1" {
		(&Logger{out: os.Stderr, minSeverityLevel: LevelInfo}).PrintFatal("dead", nil)
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestLogger_PrintFatalExits$")
	cmd.Env = append(os.Environ(), "TEST_PRINT_FATAL=1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err := cmd.Run()

	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
		t.Fatalf("error = %v, want exit code 1", err)
	}
	if !strings.Contains(stderr.String(), `"message":"dead"`) {
		t.Errorf("fatal log was not written: %s", stderr.String())
	}
}

func TestNew_ReturnsLogger(t *testing.T) {
	logger, err := New(io.Discard, LevelFatal)
	if err != nil || logger == nil {
		t.Fatalf("got (%v, %v), want a logger", logger, err)
	}
}

func TestLevel_String(t *testing.T) {
	cases := map[Level]string{LevelInfo: "Info", LevelError: "Error", LevelFatal: "Fatal", Level(9): ""}
	for level, want := range cases {
		if got := level.String(); got != want {
			t.Errorf("Level(%d) = %q, want %q", level, got, want)
		}
	}
}

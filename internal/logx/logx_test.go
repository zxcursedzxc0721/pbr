package logx

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

var fixedTime = time.Date(2026, 12, 26, 12, 34, 56, 0, time.UTC)

func fixedNow() time.Time { return fixedTime }

func TestParseLevel(t *testing.T) {
	cases := map[string]Level{
		"debug": Debug, "DEBUG": Debug, " debug ": Debug,
		"info": Info, "INFO": Info,
		"warning": Warn, "Warning": Warn,
		"error": Error, "Error": Error,
	}
	for in, want := range cases {
		got, err := ParseLevel(in)
		if err != nil || got != want {
			t.Fatalf("ParseLevel(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
	for _, bad := range []string{"warn", "trace", ""} {
		if _, err := ParseLevel(bad); err == nil {
			t.Fatalf("ParseLevel(%q) should fail", bad)
		}
	}
	_, err := ParseLevel("warn")
	if err == nil || !strings.Contains(err.Error(), "debug, info, warning, error") {
		t.Fatalf("unexpected error text: %v", err)
	}
}

func TestTextOutputAndFiltering(t *testing.T) {
	var out bytes.Buffer
	l, err := New(Options{Level: Info, Out: &out, Now: fixedNow})
	if err != nil {
		t.Fatal(err)
	}
	l.Debug("hidden")
	l.Info("hello")
	l.Warn("careful")
	l.Error("broken")
	l.Flush()

	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("lines = %d: %q", len(lines), out.String())
	}
	want := []string{
		"[INFO] [2026-12-26 12:34:56] [pbr] hello",
		"[WARNING] [2026-12-26 12:34:56] [pbr] careful",
		"[ERROR] [2026-12-26 12:34:56] [pbr] broken",
	}
	for i, w := range want {
		if lines[i] != w {
			t.Fatalf("line %d = %q, want %q", i, lines[i], w)
		}
	}
	if strings.Contains(out.String(), "\x1b[") {
		t.Fatalf("unexpected color codes: %q", out.String())
	}
	if !l.Enabled(Info) || l.Enabled(Debug) {
		t.Fatal("Enabled() wrong")
	}
	if l.Level() != Info {
		t.Fatalf("Level() = %v", l.Level())
	}
}

func TestDebugLevelShowsEverything(t *testing.T) {
	var out bytes.Buffer
	l, _ := New(Options{Level: Debug, Out: &out, Now: fixedNow})
	l.Debug("detail")
	l.Flush()
	if got := strings.TrimRight(out.String(), "\n"); got != "[DEBUG] [2026-12-26 12:34:56] [pbr] detail" {
		t.Fatalf("got %q", got)
	}
}

func TestConnectionTextAndJSON(t *testing.T) {
	var out bytes.Buffer
	l, _ := New(Options{Level: Info, Out: &out, Now: fixedNow, JSON: true})
	l.Connection("chrome.exe (42) TCP example.com:443 -> direct",
		Field{Key: "process", Value: "chrome.exe"},
		Field{Key: "pid", Value: uint32(42)},
		Field{Key: "port", Value: uint16(443)},
	)
	l.Flush()
	var m map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(out.String())), &m); err != nil {
		t.Fatalf("invalid json %q: %v", out.String(), err)
	}
	if m["event"] != EventConnection || m["level"] != "INFO" || m["source"] != "conn" ||
		m["process"] != "chrome.exe" || m["port"] != float64(443) {
		t.Fatalf("json = %#v", m)
	}
	if _, hasCount := m["count"]; hasCount {
		t.Fatalf("single record must not have count: %#v", m)
	}
	if !strings.HasPrefix(m["time"].(string), "2026-12-26T12:34:56.000") {
		t.Fatalf("time = %v", m["time"])
	}

	out.Reset()
	l2, _ := New(Options{Level: Info, Out: &out, Now: fixedNow})
	l2.Connection("chrome.exe (42) TCP example.com:443 -> direct")
	l2.Flush()
	if got := strings.TrimRight(out.String(), "\n"); got != "[INFO] [2026-12-26 12:34:56] [conn] chrome.exe (42) TCP example.com:443 -> direct" {
		t.Fatalf("text connection = %q", got)
	}
}

func TestJSONFilteringAndLevels(t *testing.T) {
	var out bytes.Buffer
	l, _ := New(Options{Level: Warn, Out: &out, Now: fixedNow, JSON: true})
	l.Info("hidden")
	l.Warn("visible", Field{Key: "k", Value: "v"})
	l.Error("failed")
	l.Flush()
	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("lines = %q", out.String())
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &m); err != nil {
		t.Fatal(err)
	}
	if m["level"] != "WARNING" || m["source"] != "pbr" || m["event"] != EventLog || m["msg"] != "visible" || m["k"] != "v" {
		t.Fatalf("entry = %#v", m)
	}
	if err := json.Unmarshal([]byte(lines[1]), &m); err != nil {
		t.Fatal(err)
	}
	if m["level"] != "ERROR" || m["msg"] != "failed" {
		t.Fatalf("entry = %#v", m)
	}
}

func TestFileMirroringAndColors(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "nested", "pbr.log")
	var out bytes.Buffer
	l, err := New(Options{Level: Info, Out: &out, Now: fixedNow, File: file, Color: true})
	if err != nil {
		t.Fatal(err)
	}
	l.Warn("important")
	l.Info("info line")
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	// Console has ANSI colors.
	if !strings.Contains(out.String(), ansiYellow) || !strings.Contains(out.String(), ansiCyan) {
		t.Fatalf("console without colors: %q", out.String())
	}
	// File is plain text and uses the same format without colors.
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if strings.Contains(text, "\x1b[") {
		t.Fatalf("log file contains colors: %q", text)
	}
	for _, w := range []string{
		"[WARNING] [2026-12-26 12:34:56] [pbr] important",
		"[INFO] [2026-12-26 12:34:56] [pbr] info line",
	} {
		if !strings.Contains(text, w) {
			t.Fatalf("log file %q missing %q", text, w)
		}
	}
	// Appending: a second logger on the same file keeps old contents.
	l2, err := New(Options{Level: Error, Out: &bytes.Buffer{}, Now: fixedNow, File: file})
	if err != nil {
		t.Fatal(err)
	}
	l2.Error("more")
	_ = l2.Close()
	data, _ = os.ReadFile(file)
	if !strings.Contains(string(data), "important") || !strings.Contains(string(data), "more") {
		t.Fatalf("append semantics broken: %q", data)
	}
}

func TestJSONNeverColored(t *testing.T) {
	var out bytes.Buffer
	l, _ := New(Options{Level: Info, Out: &out, Now: fixedNow, JSON: true, Color: true})
	l.Warn("x")
	l.Flush()
	if strings.Contains(out.String(), "\x1b[") {
		t.Fatalf("json colored: %q", out.String())
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(out.String())), &m); err != nil {
		t.Fatal(err)
	}
	if m["level"] != "WARNING" {
		t.Fatalf("level = %v", m["level"])
	}
}

func TestOpenFileError(t *testing.T) {
	dir := t.TempDir() // a directory cannot be opened as a log file
	if _, err := New(Options{File: dir}); err == nil {
		t.Fatal("expected error opening directory as log file")
	}
}

func TestFormatTextLine(t *testing.T) {
	if got := FormatTextLine(fixedTime, Error, SourcePBR, "msg"); got != "[ERROR] [2026-12-26 12:34:56] [pbr] msg" {
		t.Fatalf("got %q", got)
	}
	if got := FormatTextLine(fixedTime, Info, SourceConn, "msg"); got != "[INFO] [2026-12-26 12:34:56] [conn] msg" {
		t.Fatalf("got %q", got)
	}
}

func TestMultiLineMessageStaysOneLine(t *testing.T) {
	var out bytes.Buffer
	l, _ := New(Options{Level: Info, Out: &out, Now: fixedNow})
	l.Error("first line\nsecond line")
	l.Flush()
	if got := strings.TrimRight(out.String(), "\n"); got != "[ERROR] [2026-12-26 12:34:56] [pbr] first line | second line" {
		t.Fatalf("got %q", got)
	}
}

func TestSourceOverride(t *testing.T) {
	var out bytes.Buffer
	l, _ := New(Options{Level: Debug, Out: &out, Now: fixedNow, Source: SourceCheck})
	l.Info("from check")
	l.LogFrom(SourceEngine, Warn, EventLog, "from engine")
	l.Flush()
	want := "[INFO] [2026-12-26 12:34:56] [check] from check\n" +
		"[WARNING] [2026-12-26 12:34:56] [engine] from engine\n"
	if out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
}

func TestFoldingText(t *testing.T) {
	// Consecutive identical warnings fold into one line with (x3).
	var out bytes.Buffer
	l, _ := New(Options{Level: Info, Out: &out, Now: fixedNow})
	l.Warn("Proxy connection failed")
	l.Warn("Proxy connection failed")
	l.Warn("Proxy connection failed")
	if out.Len() != 0 {
		t.Fatalf("record flushed too early: %q", out.String())
	}
	l.Flush()
	if got := out.String(); got != "[WARNING] [2026-12-26 12:34:56] [pbr] Proxy connection failed (x3)\n" {
		t.Fatalf("folded output = %q", got)
	}

	// A different record flushes the pending group, and the new group on Close.
	out.Reset()
	l2, _ := New(Options{Level: Info, Out: &out, Now: fixedNow})
	l2.Warn("same")
	l2.Warn("same")
	l2.Info("different")
	if got := out.String(); got != "[WARNING] [2026-12-26 12:34:56] [pbr] same (x2)\n" {
		t.Fatalf("pending group not flushed on change: %q", got)
	}
	if err := l2.Close(); err != nil {
		t.Fatal(err)
	}
	want := "[WARNING] [2026-12-26 12:34:56] [pbr] same (x2)\n" +
		"[INFO] [2026-12-26 12:34:56] [pbr] different\n"
	if out.String() != want {
		t.Fatalf("after close = %q, want %q", out.String(), want)
	}

	// A single record stays without a suffix and is flushed on Close.
	out.Reset()
	l3, _ := New(Options{Level: Info, Out: &out, Now: fixedNow})
	l3.Info("once")
	if out.Len() != 0 {
		t.Fatalf("single record written too early: %q", out.String())
	}
	_ = l3.Close()
	if got := out.String(); got != "[INFO] [2026-12-26 12:34:56] [pbr] once\n" {
		t.Fatalf("single record = %q", got)
	}
}

func TestFoldingSeparatesByLevelSourceAndFields(t *testing.T) {
	var out bytes.Buffer
	l, _ := New(Options{Level: Info, Out: &out, Now: fixedNow, JSON: true})
	conn := func(pid uint32) {
		l.Connection("app.exe (1) TCP example.com:443 -> direct",
			Field{Key: "pid", Value: pid})
	}
	conn(1)
	conn(1)
	conn(2) // different fields: new group
	l.Warn("warning text")
	l.LogFrom(SourceEngine, Warn, EventLog, "warning text") // different source
	l.Flush()

	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) != 4 {
		t.Fatalf("lines = %d: %q", len(lines), out.String())
	}
	decode := func(s string) map[string]any {
		var m map[string]any
		if err := json.Unmarshal([]byte(s), &m); err != nil {
			t.Fatalf("invalid json %q: %v", s, err)
		}
		return m
	}
	m0 := decode(lines[0])
	if m0["count"] != float64(2) || m0["pid"] != float64(1) || m0["source"] != SourceConn || m0["event"] != EventConnection {
		t.Fatalf("line 0 = %#v", m0)
	}
	m1 := decode(lines[1])
	if _, has := m1["count"]; has || m1["pid"] != float64(2) {
		t.Fatalf("line 1 = %#v", m1)
	}
	m2 := decode(lines[2])
	if m2["source"] != SourcePBR || m2["msg"] != "warning text" {
		t.Fatalf("line 2 = %#v", m2)
	}
	m3 := decode(lines[3])
	if m3["source"] != SourceEngine || m3["msg"] != "warning text" {
		t.Fatalf("line 3 = %#v", m3)
	}
}

func TestFoldingJSONCount(t *testing.T) {
	var out bytes.Buffer
	l, _ := New(Options{Level: Info, Out: &out, Now: fixedNow, JSON: true})
	l.Warn("repeat")
	l.Warn("repeat")
	l.Warn("repeat")
	l.Flush()
	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) != 1 {
		t.Fatalf("lines = %d: %q", len(lines), out.String())
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &m); err != nil {
		t.Fatal(err)
	}
	if m["count"] != float64(3) || m["level"] != "WARNING" || m["source"] != "pbr" || m["event"] != "log" || m["msg"] != "repeat" {
		t.Fatalf("json = %#v", m)
	}

	// A single entry has no count field.
	out.Reset()
	l2, _ := New(Options{Level: Info, Out: &out, Now: fixedNow, JSON: true})
	l2.Warn("solo")
	l2.Flush()
	m = nil
	if err := json.Unmarshal([]byte(strings.TrimSpace(out.String())), &m); err != nil {
		t.Fatal(err)
	}
	if _, has := m["count"]; has {
		t.Fatalf("single entry must not have count: %#v", m)
	}
}

type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

func TestFoldingFlushDelay(t *testing.T) {
	out := &syncBuffer{}
	l, err := New(Options{Level: Info, Out: out, Now: fixedNow, FlushDelay: 10 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	l.Warn("timed")
	l.Warn("timed")
	deadline := time.Now().Add(2 * time.Second)
	want := "[WARNING] [2026-12-26 12:34:56] [pbr] timed (x2)\n"
	for {
		if got := out.String(); got == want {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("pending record was not flushed by timer: %q", out.String())
		}
		time.Sleep(5 * time.Millisecond)
	}
}

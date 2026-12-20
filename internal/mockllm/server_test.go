package mockllm

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func post(t testing.TB, ctx context.Context, url, body string) *http.Response {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url+"/v1/chat/completions", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func readEvents(resp *http.Response) (events []string, err error) {
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		if line := sc.Text(); strings.HasPrefix(line, "data: ") {
			events = append(events, strings.TrimPrefix(line, "data: "))
		}
	}
	return events, sc.Err()
}

func TestStreamCompletes(t *testing.T) {
	ts := httptest.NewServer(NewServer(Config{Tokens: 5}).Handler())
	defer ts.Close()

	resp := post(t, context.Background(), ts.URL, `{"model":"m","stream":true}`)
	defer resp.Body.Close()
	events, err := readEvents(resp)
	if err != nil {
		t.Fatal(err)
	}
	// role delta + 5 tokens + finish chunk + [DONE]
	if got, want := len(events), 8; got != want {
		t.Fatalf("events = %d, want %d: %v", got, want, events)
	}
	if events[len(events)-1] != "[DONE]" {
		t.Fatalf("last event = %q, want [DONE]", events[len(events)-1])
	}
}

func TestMaxTokensCaps(t *testing.T) {
	ts := httptest.NewServer(NewServer(Config{Tokens: 10}).Handler())
	defer ts.Close()

	resp := post(t, context.Background(), ts.URL, `{"model":"m","stream":true,"max_tokens":2}`)
	defer resp.Body.Close()
	events, _ := readEvents(resp)
	if got, want := len(events), 5; got != want {
		t.Fatalf("events = %d, want %d", got, want)
	}
}

func TestInjectedFailure(t *testing.T) {
	ts := httptest.NewServer(NewServer(Config{FailureRate: 1, FailureStatus: 503}).Handler())
	defer ts.Close()

	resp := post(t, context.Background(), ts.URL, `{"model":"m","stream":true}`)
	resp.Body.Close()
	if resp.StatusCode != 503 {
		t.Fatalf("status = %d, want 503", resp.StatusCode)
	}
}

func TestOmitDone(t *testing.T) {
	ts := httptest.NewServer(NewServer(Config{Tokens: 3, OmitDone: true}).Handler())
	defer ts.Close()

	resp := post(t, context.Background(), ts.URL, `{"model":"m","stream":true}`)
	defer resp.Body.Close()
	events, _ := readEvents(resp)
	if events[len(events)-1] == "[DONE]" {
		t.Fatal("expected no [DONE]")
	}
}

func TestDisconnectTruncatesStream(t *testing.T) {
	ts := httptest.NewServer(NewServer(Config{Tokens: 10, DisconnectAfter: 3}).Handler())
	defer ts.Close()

	resp := post(t, context.Background(), ts.URL, `{"model":"m","stream":true}`)
	defer resp.Body.Close()
	events, err := readEvents(resp)
	if err == nil {
		t.Fatal("expected a read error from an aborted stream")
	}
	for _, e := range events {
		if e == "[DONE]" {
			t.Fatal("aborted stream must not contain [DONE]")
		}
	}
}

func TestClientCancelReleasesInflight(t *testing.T) {
	s := NewServer(Config{Tokens: 1000, TokenInterval: 10 * time.Millisecond})
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()

	ctx, cancel := context.WithCancel(context.Background())
	resp := post(t, ctx, ts.URL, `{"model":"m","stream":true}`)
	// Read the first event, then hang up.
	br := bufio.NewReader(resp.Body)
	if _, err := br.ReadString('\n'); err != nil {
		t.Fatal(err)
	}
	cancel()
	resp.Body.Close()

	deadline := time.Now().Add(2 * time.Second)
	for s.inflight.Load() != 0 {
		if time.Now().After(deadline) {
			t.Fatalf("inflight = %d after cancel, want 0", s.inflight.Load())
		}
		time.Sleep(10 * time.Millisecond)
	}
	if s.canceled.Load() != 1 {
		t.Fatalf("canceled = %d, want 1", s.canceled.Load())
	}
}

func BenchmarkStream(b *testing.B) {
	ts := httptest.NewServer(NewServer(Config{Tokens: 16, FirstTokenDelay: 0, TokenInterval: 0}).Handler())
	defer ts.Close()
	body := `{"model":"m","stream":true}`
	for i := 0; i < b.N; i++ {
		resp := post(b, context.Background(), ts.URL, body)
		if _, err := readEvents(resp); err != nil {
			b.Fatal(err)
		}
		resp.Body.Close()
	}
}

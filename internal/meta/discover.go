package meta

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"
)

// ErrNotFound is TMDb's answer for a number it does not know.
var ErrNotFound = errors.New("TMDb does not know this title")

type cached struct {
	body []byte
	exp  time.Time
}

// Get fetches a TMDb endpoint and decodes its JSON into out. Answers are kept for ttl, so
// the same Discover page asked for by several people costs one call.
func (t *TMDB) Get(ctx context.Context, endpoint string, q url.Values, ttl time.Duration, out any) error {
	key := t.Key()
	if strings.TrimSpace(key) == "" {
		return errNoKey
	}
	if q == nil {
		q = url.Values{}
	}
	ck := endpoint + "?" + q.Encode()
	if b, ok := t.recall(ck); ok {
		return json.Unmarshal(b, out)
	}
	q2 := url.Values{}
	for k, v := range q {
		q2[k] = append([]string(nil), v...)
	}
	resp, err := t.Client.Do(t.request(ctx, key, endpoint, q2))
	if err != nil {
		return hideURL(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == 404 {
		return ErrNotFound
	}
	if resp.StatusCode != 200 {
		return fmt.Errorf("TMDb: %s", resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return hideURL(err)
	}
	if err := json.Unmarshal(b, out); err != nil {
		return err
	}
	if len(b) <= 1<<20 { // keep everyday answers; an unusually large one is not worth the memory
		t.keep(ck, b, ttl)
	}
	return nil
}

// hideURL drops the address from a network error: TMDb's short keys travel in it.
func hideURL(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return fmt.Errorf("TMDb could not be reached (%v)", ue.Err)
	}
	return err
}

func (t *TMDB) recall(k string) ([]byte, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	c, ok := t.mem[k]
	if !ok || time.Now().After(c.exp) {
		return nil, false
	}
	return c.body, true
}

func (t *TMDB) keep(k string, b []byte, ttl time.Duration) {
	if ttl <= 0 {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.mem == nil {
		t.mem = map[string]cached{}
	}
	if len(t.mem) >= 3000 { // drop what is stale; if that is not enough, start over
		now := time.Now()
		for k, c := range t.mem {
			if now.After(c.exp) {
				delete(t.mem, k)
			}
		}
		if len(t.mem) >= 3000 {
			t.mem = map[string]cached{}
		}
	}
	t.mem[k] = cached{b, time.Now().Add(ttl)}
}

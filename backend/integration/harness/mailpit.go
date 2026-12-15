package harness

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"
)

type Mailpit struct {
	BaseURL string
	HTTP    *http.Client
}

type Email struct {
	ID          string
	Subject     string
	To          []string
	Text        string
	HTML        string
	Attachments []Attachment
}

type Attachment struct {
	PartID      string
	FileName    string
	ContentType string
	Size        int
}

type mailSummary struct {
	ID      string `json:"ID"`
	Subject string `json:"Subject"`
	To      []struct {
		Address string `json:"Address"`
	} `json:"To"`
}

func (m *Mailpit) Messages(t testing.TB, to string) []mailSummary {
	t.Helper()

	query := url.Values{"query": {fmt.Sprintf("to:%q", to)}, "limit": {"200"}}
	var result struct {
		Messages []mailSummary `json:"messages"`
	}
	m.getJSON(t, "/api/v1/search?"+query.Encode(), &result)

	exact := result.Messages[:0]
	for _, message := range result.Messages {
		for _, recipient := range message.To {
			if strings.EqualFold(recipient.Address, to) {
				exact = append(exact, message)
				break
			}
		}
	}
	return exact
}

func (m *Mailpit) Count(t testing.TB, to, subject string) int {
	t.Helper()
	count := 0
	for _, message := range m.Messages(t, to) {
		if strings.Contains(message.Subject, subject) {
			count++
		}
	}
	return count
}

func (m *Mailpit) WaitFor(t testing.TB, to, subject string, n int, timeout time.Duration) Email {
	t.Helper()

	var found []mailSummary
	Eventually(t, timeout, fmt.Sprintf("email %q to %s", subject, to), func() error {
		found = found[:0]
		for _, message := range m.Messages(t, to) {
			if strings.Contains(message.Subject, subject) {
				found = append(found, message)
			}
		}
		if len(found) < n {
			return fmt.Errorf("%d of %d emails arrived", len(found), n)
		}
		return nil
	})

	return m.Message(t, found[0].ID)
}

func (m *Mailpit) WaitForOne(t testing.TB, to, subject string) Email {
	t.Helper()
	return m.WaitFor(t, to, subject, 1, 30*time.Second)
}

func (m *Mailpit) ExpectCount(t testing.TB, to, subject string, n int, wait time.Duration) {
	t.Helper()
	time.Sleep(wait)
	if got := m.Count(t, to, subject); got != n {
		t.Fatalf("expected %d emails %q to %s, got %d", n, subject, to, got)
	}
}

func (m *Mailpit) Message(t testing.TB, id string) Email {
	t.Helper()

	var message struct {
		ID      string `json:"ID"`
		Subject string `json:"Subject"`
		To      []struct {
			Address string `json:"Address"`
		} `json:"To"`
		Text        string       `json:"Text"`
		HTML        string       `json:"HTML"`
		Attachments []Attachment `json:"Attachments"`
	}
	m.getJSON(t, "/api/v1/message/"+url.PathEscape(id), &message)

	email := Email{ID: message.ID, Subject: message.Subject, Text: message.Text, HTML: message.HTML, Attachments: message.Attachments}
	for _, to := range message.To {
		email.To = append(email.To, to.Address)
	}
	return email
}

func (m *Mailpit) AttachmentData(t testing.TB, email Email, attachment Attachment) []byte {
	t.Helper()
	return m.get(t, "/api/v1/message/"+url.PathEscape(email.ID)+"/part/"+url.PathEscape(attachment.PartID))
}

func (m *Mailpit) getJSON(t testing.TB, path string, v any) {
	t.Helper()
	if err := json.Unmarshal(m.get(t, path), v); err != nil {
		t.Fatalf("decode mailpit response of %s: %v", path, err)
	}
}

func (m *Mailpit) get(t testing.TB, path string) []byte {
	t.Helper()
	res, err := m.HTTP.Get(m.BaseURL + path)
	if err != nil {
		t.Fatalf("mailpit %s: %v", path, err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil || res.StatusCode != http.StatusOK {
		t.Fatalf("mailpit %s: status %d, %v: %s", path, res.StatusCode, err, data)
	}
	return data
}

var oneTimeToken = regexp.MustCompile(`\b[A-Z2-7]{26}\b`)

func (e Email) Token(t testing.TB) string {
	t.Helper()
	token := oneTimeToken.FindString(e.Text)
	if token == "" {
		t.Fatalf("no token in email %q:\n%s", e.Subject, e.Text)
	}
	return token
}

func (e Email) Link() string {
	for _, field := range strings.Fields(e.Text) {
		if strings.HasPrefix(field, "https://") || strings.HasPrefix(field, "http://") {
			return field
		}
	}
	return ""
}

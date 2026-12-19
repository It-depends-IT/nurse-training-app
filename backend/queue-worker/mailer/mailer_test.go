package mailer

import (
	"bytes"
	"strings"
	"testing"
)

func TestHTMLEmailsKeepPlainTextAndEmbedTheLogo(t *testing.T) {
	m := &Mailer{From: "noreply@example.nl"}
	msg, err := m.build(Message{
		ToName: "Sanne", ToAddress: "sanne@example.nl", Subject: "Test",
		Body: "plain body", HTML: `<img src="cid:company-logo">`,
		Attachments: []Attachment{
			{Name: "logo.png", ContentType: "image/png", Data: []byte("png"), ContentID: "company-logo"},
			{Name: "certificaat.pdf", ContentType: "application/pdf", Data: []byte("%PDF")},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	if _, err := msg.WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	raw := buf.String()

	for _, want := range []string{
		"multipart/mixed", "multipart/related", "multipart/alternative",
		"text/plain", "text/html", "Content-Id: <company-logo>",
		"Content-Disposition: inline; filename=\"logo.png\"",
		"Content-Disposition: attachment; filename=\"certificaat.pdf\"",
	} {
		if !strings.Contains(raw, want) {
			t.Errorf("message misses %q:\n%s", want, raw)
		}
	}
	if strings.Index(raw, "text/plain") > strings.Index(raw, "text/html") {
		t.Error("plain text must come before HTML, so clients prefer the HTML")
	}
}

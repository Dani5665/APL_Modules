package http

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"haynesproform/internal/dates"
	"haynesproform/internal/external/mock"
)

func TestFeedbackIsEmailedToAssignedRecipients(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	sofia := h.seedStore(mock.StoreSofia, mock.MandantSofia)
	const email = "prodavach@example.com"
	h.seedUser(email, sofia)
	s := h.loginUser(email)

	rec := s.get("/feedback")
	assertStatus(t, rec, http.StatusOK)
	assertContains(t, rec, "Препоръки", "подобрения", `name="feedback"`)

	// Nobody is assigned yet: the user is told it failed, nothing is queued.
	rec = s.post("/feedback", url.Values{"feedback": {"Добавете експорт."}})
	assertStatus(t, rec, http.StatusSeeOther)
	if !strings.Contains(rec.Header().Get("Location"), "err=feedback_failed") {
		t.Errorf("location = %q, want the failure flash", rec.Header().Get("Location"))
	}

	if err := h.db.SetTemplateRecipients(ctx, "feedback_submitted", "admin@example.com", dates.NowUTC()); err != nil {
		t.Fatalf("set recipients: %v", err)
	}

	// Empty text is refused.
	assertStatus(t, s.post("/feedback", url.Values{"feedback": {"   "}}), http.StatusUnprocessableEntity)

	rec = s.post("/feedback", url.Values{"feedback": {"Добавете <b>експорт</b>."}})
	assertStatus(t, rec, http.StatusSeeOther)
	if !strings.Contains(rec.Header().Get("Location"), "msg=feedback_sent") {
		t.Errorf("location = %q, want the success flash", rec.Header().Get("Location"))
	}

	msgs, total, err := h.db.ListOutbox(ctx, "", 10, 0)
	if err != nil || total != 1 {
		t.Fatalf("outbox = %d, %v; want 1 email", total, err)
	}
	var body string
	if err := h.db.QueryRowContext(ctx,
		`SELECT body_html FROM email_outbox WHERE template_key = 'feedback_submitted'`).Scan(&body); err != nil {
		t.Fatalf("no feedback email: %v", err)
	}
	if msgs[0].Recipients != "admin@example.com" ||
		!strings.Contains(body, "Добавете &lt;b&gt;експорт&lt;/b&gt;.") || !strings.Contains(body, email) {
		t.Errorf("email to %q:\n%s", msgs[0].Recipients, body)
	}
}

func TestFeedbackTemplateHasAssignableRecipients(t *testing.T) {
	h := newHarness(t)
	s, _ := adminSetup(t, h)
	rec := s.get("/admin/settings/templates/feedback_submitted")
	assertStatus(t, rec, http.StatusOK)
	assertContains(t, rec, `name="recipients"`)
}

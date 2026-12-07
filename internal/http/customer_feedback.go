package http

import (
	"net/http"
	"strings"
	"unicode/utf8"

	"haynesproform/internal/audit"
)

// feedbackMax is the longest suggestion accepted, in characters.
const feedbackMax = 2000

type feedbackView struct {
	view
	Text   string
	Max    int
	Errors []string
}

func (a *App) renderFeedback(w http.ResponseWriter, r *http.Request, text string, errs []string, status int) {
	v := feedbackView{view: a.newView(r, "Препоръки", "feedback"), Text: text, Max: feedbackMax, Errors: errs}
	if err := a.render.render(w, status, LayoutCustomer, "customer/feedback", v); err != nil {
		a.serverError(w, r, err)
	}
}

// handleFeedbackForm shows the suggestions page.
func (a *App) handleFeedbackForm(w http.ResponseWriter, r *http.Request) {
	a.renderFeedback(w, r, "", nil, http.StatusOK)
}

// handleFeedbackSubmit emails a user's suggestion to the recipients an
// administrator assigned to the feedback template. Nothing is stored: the email
// is the record.
func (a *App) handleFeedbackSubmit(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := userFrom(ctx)

	if err := parseForm(w, r); err != nil {
		a.renderError(w, r, http.StatusBadRequest, "Невалидна заявка", "Заявката не може да бъде прочетена.")
		return
	}
	text := strings.TrimSpace(r.PostFormValue("feedback"))

	var errs []string
	switch n := utf8.RuneCountInString(text); {
	case n == 0:
		errs = append(errs, "Напишете вашата препоръка.")
	case n > feedbackMax:
		errs = append(errs, "Препоръката може да е най-много 2000 символа.")
	}
	if len(errs) > 0 {
		a.renderFeedback(w, r, text, errs, http.StatusUnprocessableEntity)
		return
	}

	names := make([]string, 0, len(u.Stores))
	for _, s := range u.Stores {
		names = append(names, s.Name)
	}
	if !a.queueFeedback(ctx, u, strings.Join(names, ", "), text) {
		redirectWithError(w, r, "/feedback", "feedback_failed")
		return
	}

	a.Audit.Record(ctx, audit.UserActor(u.ID, u.Email), audit.FeedbackSubmitted,
		"", a.clientIP(r), map[string]any{"length": utf8.RuneCountInString(text)})
	redirectWithFlash(w, r, "/feedback", "feedback_sent")
}

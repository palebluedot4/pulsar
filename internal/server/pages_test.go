package server

import (
	"net/http"
	"net/url"
	"regexp"
	"testing"

	"github.com/palebluedot4/pulsar/internal/postgres/postgrestest"
)

// loadsOrLinks matches the attributes and elements by which a page loads a
// resource or links to another page. A form's action is neither.
var loadsOrLinks = regexp.MustCompile(`(?i)\s(?:src|srcset|href|data|poster|background|style)\s*=|<(?:link|style|img|iframe|object|embed|base|meta\s+http-equiv)\b|url\(|@import`)

// REQ-BCP-24: no page has a link or loads a resource, so none can send its
// URL, which may hold an authorization request, to another site.
func TestPagesLoadAndLinkNothing(t *testing.T) {
	t.Parallel()

	b := &browser{t: t, handler: newFlowHandler(t, postgrestest.Open(t, postgrestest.NewDatabase(t)))}
	pages := map[string]response{}
	pages["login"] = b.get()
	pages["failed login"] = b.login("alice", "wrong", nil)
	pages["error"] = b.authorize(http.MethodGet, nil)
	pages["consent"] = b.signIn(b.authorize(http.MethodGet, offlineAccessParams()))
	pages["form post"] = b.authorize(http.MethodGet, withFormPost(url.Values{"response_type": {"token"}}))
	pages["signed in"] = b.get()
	pages["logout confirmation"] = b.logout(http.MethodGet, nil)
	pages["logout outcome"] = b.answerLogout(pages["logout confirmation"], confirmLogout)
	for name, page := range pages {
		if !wholePage(page) {
			t.Errorf("%s: body = %q, want a page", name, page.body)
		}
		if got := loadsOrLinks.FindString(page.body); got != "" {
			t.Errorf("%s page holds %q, want nothing loaded and no link; body %q", name, got, page.body)
		}
	}
}

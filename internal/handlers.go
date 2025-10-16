package internal

import (
	"fmt"
	"net/http"
	"net/url"
	"gogul/internal/pages"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	pages.Home().Render(r.Context(), w)
}

func RedirectHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	pdf := r.URL.Query().Has("pdf")
	csv := r.URL.Query().Has("csv")
	noAI := r.URL.Query().Has("noai")
	reddit := r.URL.Query().Has("reddit")

	q := query
	if pdf {
		q += " filetype:pdf"
	}
	if csv {
		q += " filetype:csv"
	}
	if reddit {
		q += " site:reddit.com"
	}

	redirectURL := fmt.Sprintf("https://www.google.com/search?q=%s", url.QueryEscape(q))
	if noAI {
		redirectURL += "&udm=14"
	}

	http.Redirect(w, r, redirectURL, http.StatusFound)
}

package main

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
)

const invoiceNoticeCookie = "pocketcfo_notice"

type invoiceNotice struct {
	Deleted string
	Issued  string
}

func redirectWithInvoiceNotice(w http.ResponseWriter, r *http.Request, kind, number string) {
	http.SetCookie(w, &http.Cookie{
		Name: invoiceNoticeCookie, Value: kind + ":" + number, Path: "/invoicing",
		MaxAge: 300, HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: r.TLS != nil,
	})
	http.Redirect(w, r, "/invoicing", http.StatusSeeOther)
}

func takeInvoiceNotice(w http.ResponseWriter, r *http.Request) invoiceNotice {
	c, err := r.Cookie(invoiceNoticeCookie)
	if err != nil {
		return invoiceNotice{}
	}
	http.SetCookie(w, &http.Cookie{Name: invoiceNoticeCookie, Path: "/invoicing", MaxAge: -1})
	kind, number, _ := strings.Cut(c.Value, ":")
	if !draftNumberPattern.MatchString(number) {
		return invoiceNotice{}
	}
	switch kind {
	case "deleted":
		return invoiceNotice{Deleted: number}
	case "issued":
		return invoiceNotice{Issued: number}
	}
	return invoiceNotice{}
}

const askNoticeCookie = "pocketcfo_ask"

const maxSaidInCookie = 1000

type askNotice struct {
	Said        string `json:"said"`
	Instruction string `json:"instruction,omitempty"`
}

func redirectWithAskNotice(w http.ResponseWriter, r *http.Request, number string, n askNotice, saved bool) {
	if len(n.Said) > maxSaidInCookie {
		n.Said = n.Said[:maxSaidInCookie] + "…"
	}
	raw, _ := json.Marshal(n)
	page := "/invoicing/drafts/" + number
	http.SetCookie(w, &http.Cookie{
		Name: askNoticeCookie, Value: base64.RawURLEncoding.EncodeToString(raw), Path: page,
		MaxAge: 300, HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: r.TLS != nil,
	})
	if saved {
		page += "?saved=1"
	}
	http.Redirect(w, r, page, http.StatusSeeOther)
}

func takeAskNotice(w http.ResponseWriter, r *http.Request) askNotice {
	c, err := r.Cookie(askNoticeCookie)
	if err != nil {
		return askNotice{}
	}
	http.SetCookie(w, &http.Cookie{Name: askNoticeCookie, Path: r.URL.Path, MaxAge: -1})
	raw, err := base64.RawURLEncoding.DecodeString(c.Value)
	if err != nil {
		return askNotice{}
	}
	var n askNotice
	if json.Unmarshal(raw, &n) != nil {
		return askNotice{}
	}
	return n
}

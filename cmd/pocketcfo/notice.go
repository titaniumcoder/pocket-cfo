package main

import (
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

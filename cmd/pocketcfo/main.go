package main

import (
	"context"
	"html/template"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/atombender/go-jsonschema/pkg/types"

	"github.com/titaniumcoder/pocket-cfo/internal/auth"
	financeconfig "github.com/titaniumcoder/pocket-cfo/internal/finance/config"
	"github.com/titaniumcoder/pocket-cfo/internal/finance/tracker"
	"github.com/titaniumcoder/pocket-cfo/internal/llm"
	"github.com/titaniumcoder/pocket-cfo/internal/mail"
	"github.com/titaniumcoder/pocket-cfo/internal/money"
	"github.com/titaniumcoder/pocket-cfo/internal/render"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/invoice"
	"github.com/titaniumcoder/pocket-cfo/internal/stats"
	"github.com/titaniumcoder/pocket-cfo/internal/users"
	"github.com/titaniumcoder/pocket-cfo/internal/webui"
)

type server struct {
	cfg         config
	undeployed  undeployedCache
	httpClient  *http.Client
	indexTmpl   *template.Template
	clientTmpl  *template.Template
	infoTmpl    *template.Template
	uploadsTmpl *template.Template
	sendTmpl    *template.Template
	draftTmpl   *template.Template
	sent        *sentStore

	uploads      *uploadsStore
	llm          *llm.Client
	uploadJobs   *uploadJobs
	sheets       *sheetJobs
	draftCommits sync.Mutex
	inbound      *inboundDesk
	sendMail     func(ctx context.Context, m mail.Message) error
	previews     *previewLedger

	tracker    *tracker.Tracker
	togglTrack *tracker.Toggl
	togglFocus *tracker.Toggl

	emailRequestMu   sync.Mutex
	emailRequestedAt map[string]time.Time
	emailPerIP       hourlyLimiter
	emailGlobal      hourlyLimiter

	loginOnce      sync.Once
	loginStoreData *loginStore
}

func buildTogglClients(cfg financeconfig.Config, httpClient *http.Client, cacheDir string) (track, focus *tracker.Toggl) {
	if cfg.TogglToken != "" && cfg.TogglWorkspace != "" {
		track = &tracker.Toggl{
			Token:       cfg.TogglToken,
			WorkspaceID: cfg.TogglWorkspace,
			ProjectIDs:  cfg.TogglProjects,
			HTTP:        togglHTTPClient(httpClient),
			Loc:         time.Local,
			CacheDir:    cacheDir,
		}
	}
	if cfg.Toggl2Key != "" {
		focus = tracker.NewFocus(tracker.FocusConfig{
			Key:            cfg.Toggl2Key,
			OrganizationID: cfg.Toggl2Organization,
			WorkspaceID:    cfg.Toggl2Workspace,
			ProjectIDs:     cfg.Toggl2Projects,
			KeyExpiresAt:   cfg.Toggl2KeyExpiresAt,
		}, togglHTTPClient(httpClient))
		focus.Loc = time.Local
		focus.CacheDir = cacheDir
	}
	return track, focus
}

func selectHours(mode string, track, focus *tracker.Toggl) tracker.HoursSource {
	switch mode {
	case togglModeTrack:
		if track != nil {
			return track
		}
	case togglModeFocus:
		if focus != nil {
			return focus
		}
	case togglModeBoth:
		if track != nil && focus != nil {
			return tracker.Both(track, focus)
		}
	}
	return nil
}

func buildTracker(cfg financeconfig.Config, hours tracker.HoursSource, httpClient *http.Client, budgetDir string) *tracker.Tracker {
	return &tracker.Tracker{
		Toggl:            hours,
		Holidays:         &tracker.Holidays{Country: cfg.Country, Subdivision: cfg.Subdivision, HTTP: httpClient},
		Budget:           &tracker.Budget{FS: os.DirFS(budgetDir)},
		Accounts:         &tracker.Accounts{FS: os.DirFS(budgetDir)},
		Actuals:          &tracker.Actuals{FS: os.DirFS(budgetDir)},
		HoursPerDay:      cfg.HoursPerDay,
		Loc:              time.Local,
		VacationDays:     cfg.AnnualVacationDays,
		RateCents:        cfg.HourlyRateCents,
		RateCurrency:     cfg.Currency,
		Personal:         tracker.PersonalParams{Legislation: cfg.Legislation, Salary: cfg.Salary},
		IgnoredClientIDs: ignoredClientIDs(cfg.TogglIgnoredClientIDs),
		Start:            cfg.StartMonth,
	}
}

func ignoredClientIDs(ids []int) map[int]bool {
	if len(ids) == 0 {
		return nil
	}
	out := make(map[int]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out
}

const togglTimeout = 60 * time.Second

func togglHTTPClient(shared *http.Client) *http.Client {
	c := *shared
	c.Timeout = togglTimeout
	return &c
}

func main() {
	cfg := loadConfig()

	httpClient := &http.Client{Timeout: 15 * time.Second}
	track, focus := buildTogglClients(cfg.finance, httpClient, cfg.togglCacheDir)
	if track != nil && focus != nil {
		log.Printf("pocketcfo: %s feeds the dashboard (TOGGL_MODE=%q)", togglModeLabel(cfg.togglMode), cfg.finance.TogglMode)
	}
	s := &server{
		cfg:              cfg,
		httpClient:       httpClient,
		tracker:          buildTracker(cfg.finance, selectHours(cfg.togglMode, track, focus), httpClient, budgetDir),
		togglTrack:       track,
		togglFocus:       focus,
		indexTmpl:        mustPageTemplate(templatesDir + "/index.html"),
		clientTmpl:       template.Must(template.New("client.html").Funcs(templateFuncs).ParseFiles(templatesDir + "/client.html")),
		infoTmpl:         mustPageTemplate(templatesDir + "/info.html"),
		emailRequestedAt: map[string]time.Time{},
	}
	s.uploads = mustOpenUploads(cfg)
	s.uploadJobs = newUploadJobs()
	s.sheets = newSheetJobs()
	s.uploadsTmpl = mustPageTemplate(templatesDir + "/uploads.html")
	s.sendTmpl = mustPageTemplate(templatesDir + "/send.html")
	s.draftTmpl = mustPageTemplate(templatesDir + "/draft.html")
	s.sent = openSentStore(cfg)
	if cfg.openAIKey != "" {
		s.llm = mustOpenParser(cfg, httpClient)
	}
	s.sendMail = func(ctx context.Context, m mail.Message) error {
		return mail.Send(ctx, httpClient, cfg.sesRegion, m)
	}
	inboundDesk, err := newInboundDesk(cfg, httpClient)
	if err != nil {
		log.Fatalf("pocketcfo: %v", err)
	}
	s.inbound = inboundDesk
	if s.inbound != nil {
		log.Printf("pocketcfo: timesheets arrive by mail through %s, from %s", cfg.inboundTopicArn, strings.Join(cfg.inboundSenders, ", "))
	}
	s.resumeUnfinishedUploads()
	s.previews = openPreviewLedger(cfg)
	s.announcePreviewsInTheBackground()

	warmCtx, stopWarming := context.WithCancel(context.Background())
	defer stopWarming()
	go s.tracker.Warm(warmCtx, togglRefreshInterval())

	mux := s.routes()

	addr := ":" + cfg.port
	log.Printf("pocketcfo listening on %s", addr)
	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}

func mustPageTemplate(path string) *template.Template {
	t := template.Must(template.New(filepath.Base(path)).Funcs(templateFuncs).Parse(webui.HeaderTemplate))
	return template.Must(t.ParseFiles(path))
}

var templateFuncs = template.FuncMap{
	"add": func(a, b int) int { return a + b },
	// The dashboard's amounts carry no currency symbol: every figure shown
	// is euro, while the invoice PDF keeps its own currency field.
	"money": render.FormatAmount,
	"date":  render.FormatDate,
	"dateptr": func(d *types.SerializableDate) string {
		if d == nil {
			return ""
		}
		return render.FormatDate(*d)
	},
	"deref": func(i *int) int {
		if i == nil {
			return 0
		}
		return *i
	},
	"amount": func(v float64) string {
		return render.FormatAmount(int64(math.Round(v * 100)))
	},
	"datetime": func(t time.Time) string {
		return t.Format("02.01.2006 15:04")
	},
	"join": strings.Join,
}

func (s *server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/invoicing" {
		http.NotFound(w, r)
		return
	}

	sess, ok := s.currentSession(r)
	if !ok || !s.authenticated(sess) {
		s.rememberDestination(w, r)
		tracker.RenderLogin(w, "", s.emailLoginAvailable())
		return
	}
	if redirect, forbidden := s.checkInvoicingAccess(sess); forbidden {
		http.Error(w, "you don't have access to invoicing", http.StatusForbidden)
		return
	} else if redirect != "" {
		http.Redirect(w, r, redirect, http.StatusFound)
		return
	}

	view, err := s.loadInvoicingView(r, sess, takeInvoiceNotice(w, r))
	if err != nil {
		serverError(w, r, "loading data", err)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.indexTmpl.Execute(w, view); err != nil {
		serverError(w, r, "loading data", err)
	}
}

func (s *server) checkInvoicingAccess(sess auth.Session) (redirect string, forbidden bool) {
	if s.authenticatedForPart(sess, users.PartInvoicing) {
		return "", false
	}
	if sess.HasPart(users.PartFinance) {
		return "/", false
	}
	return "", true
}

func (s *server) loadInvoicingView(r *http.Request, sess auth.Session, notice invoiceNotice) (any, error) {
	recipients, err := stats.LoadRecipients(recipientsDir)
	if err != nil {
		return nil, err
	}
	invoices, err := stats.LoadInvoices(invoicesDir)
	if err != nil {
		return nil, err
	}
	paid, err := stats.LoadPaid(paidInvoicesPath)
	if err != nil {
		return nil, err
	}

	var selectedYear *int
	if raw := r.URL.Query().Get("year"); raw != "" {
		y, err := strconv.Atoi(raw)
		if err == nil {
			selectedYear = &y
		}
	}

	years, recipientRows, invoiceRows, err := stats.Aggregate(invoices, recipients, paid, selectedYear, time.Now())
	if err != nil {
		return nil, err
	}
	if selectedYear != nil && !slices.Contains(years, *selectedYear) {
		selectedYear = nil
		_, recipientRows, invoiceRows, err = stats.Aggregate(invoices, recipients, paid, nil, time.Now())
		if err != nil {
			return nil, err
		}
	}

	var portalLinks map[int]string
	if s.authorized(sess) {
		portalLinks = s.portalLinks(recipients)
	}

	undeployed := s.undeployedCommits(r.Context())
	return struct {
		Header       webui.Header
		Years        []int
		SelectedYear *int
		Recipients   []stats.RecipientRow
		Invoices     []stats.InvoiceRow
		PortalLinks  map[int]string
		PDFCurrent   map[string]bool
		CanSend      bool
		CanEdit      bool
		CanWrite     bool
		LastNumber   string
		Deleted      string
		Issued       string
		Undeployed   int
		Moved        map[string]string
	}{
		Header:       s.header(sess, webui.PageInvoicing, webui.ParsePeriod(r.URL.Query().Get("year"), r.URL.Query().Get("month"))),
		Years:        years,
		SelectedYear: selectedYear,
		Recipients:   recipientRows,
		Invoices:     invoiceRows,
		PortalLinks:  portalLinks,
		PDFCurrent:   pdfCurrentMap(invoices),
		CanSend:      s.canSendInvoices(sess),
		CanEdit:      s.admin(sess),
		CanWrite:     s.admin(sess) && s.apiService().Store != nil,
		LastNumber:   s.lastInvoiceNumber(),
		Deleted:      notice.Deleted,
		Issued:       notice.Issued,
		Undeployed:   undeployed,
		Moved:        s.draftsMovedInTheRepo(r.Context(), undeployed, invoiceRows),
	}, nil
}

func pdfCurrentMap(invoices []*invoice.InvoiceJson) map[string]bool {
	manifest, err := render.LoadManifest(renderManifestPath)
	if err != nil {
		manifest = render.Manifest{}
	}

	current := make(map[string]bool, len(invoices))
	for _, inv := range invoices {
		totals, err := money.Compute(inv)
		if err != nil {
			current[inv.Number] = false
			continue
		}
		current[inv.Number] = render.IsCurrent(inv, totals, manifest, buildDir)
	}
	return current
}

func (s *server) handleInvoicePDF(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.currentSession(r)
	if !ok || !s.authenticated(sess) {
		s.rememberDestination(w, r)
		http.Redirect(w, r, "/auth/login", http.StatusFound)
		return
	}
	// Invoice PDFs are invoicing-part material: a read-only login without
	// the part — finance or accounting viewers, parts-less clients — gets
	// no PDF links anywhere and must not reach the files by URL either.
	if !sess.HasPart(users.PartInvoicing) {
		http.Error(w, "you don't have access to invoicing", http.StatusForbidden)
		return
	}

	file := r.PathValue("file")
	if !strings.HasSuffix(file, ".pdf") || strings.Contains(file, "/") || strings.Contains(file, "..") {
		http.NotFound(w, r)
		return
	}
	if !stillPaid(file) {
		http.NotFound(w, r)
		return
	}
	path := buildDir + "/" + file
	if _, err := os.Stat(path); err != nil {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, path)
}

func (s *server) financeMonthSub(w http.ResponseWriter, r *http.Request) {
	if r.PathValue("action") != "spending" {
		http.NotFound(w, r)
		return
	}
	s.financeSpending(w, r)
}

func (s *server) handleStatic(w http.ResponseWriter, r *http.Request) {
	file := r.PathValue("file")
	if file == "" || strings.Contains(file, "/") || strings.Contains(file, "..") {
		http.NotFound(w, r)
		return
	}
	path := filepath.Join(staticDir, file)
	if _, err := os.Stat(path); err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFile(w, r, path)
}

func stillPaid(file string) bool {
	if !strings.HasSuffix(file, "-paid.pdf") {
		return true
	}
	paid, err := stats.LoadPaid(paidInvoicesPath)
	if err != nil {
		log.Printf("paid-invoices: %v", err)
		return false
	}
	_, ok := paid[strings.TrimSuffix(file, "-paid.pdf")]
	return ok
}

func serverError(w http.ResponseWriter, r *http.Request, what string, err error) {
	log.Printf("%s %s: %s: %v", r.Method, r.URL.Path, what, err)
	http.Error(w, "Something went wrong.", http.StatusInternalServerError)
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /static/{file}", s.handleStatic)
	mux.HandleFunc("GET /auth/login", s.handleLogin)
	mux.HandleFunc("GET /auth/callback", s.handleCallback)
	mux.HandleFunc("GET /auth/logout", s.handleLogout)
	mux.HandleFunc("POST /auth/logout", s.handleLogout)
	mux.HandleFunc("GET /auth/email", s.handleEmailLoginForm)
	mux.HandleFunc("POST /auth/email", s.handleEmailLoginRequest)
	mux.HandleFunc("GET /auth/email/callback", s.handleEmailLoginCallback)
	mux.HandleFunc("GET /invoicing/invoices/{file}", s.handleInvoicePDF)
	mux.HandleFunc("GET /invoicing/client", s.handleClientPortal)
	mux.HandleFunc("GET /invoicing/client/{token}", s.handleClientPortal)
	mux.HandleFunc("GET /invoicing/client/invoices/{file}", s.handleClientInvoicePDF)
	mux.HandleFunc("GET /invoicing/client/{token}/invoices/{file}", s.handleClientInvoicePDF)
	mux.HandleFunc("GET /robots.txt", s.handleRobots)
	mux.HandleFunc("GET /invoicing", s.handleIndex)
	mux.HandleFunc("GET /info", s.handleInfo)

	mux.HandleFunc("POST /refresh", s.handleRefresh)
	mux.HandleFunc("POST /toggl/reset", s.handleTogglReset)
	mux.HandleFunc("POST /minimal", s.handleMinimalToggle)

	mux.HandleFunc("GET /{$}", s.financeCurrentMonth)
	mux.HandleFunc("GET /{year}", s.financeYear)
	mux.HandleFunc("GET /{year}/{month}", s.financeMonth)
	mux.HandleFunc("GET /{year}/{month}/{action}", s.financeMonthSub)

	s.registerAPI(mux)
	s.registerUploads(mux)
	s.registerInbound(mux)
	s.registerSend(mux)
	s.registerDrafts(mux)

	return securityHeaders(mux)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy",
			"default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; "+
				"object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
		h.Set("X-Frame-Options", "DENY")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

package main

import (
	"fmt"
	"os"
)

var plannedCommands = []struct {
	name string
	desc string
}{
	{"duplicate", "duplicate an existing invoice"},
	{"index", "build build/index.json and build/stats.json"},
}

var commands = map[string]func([]string) int{
	"help":      runHelp,
	"render":    runRender,
	"translate": runTranslate,
	"delete":    runDelete,
	"prune":     runPrune,
	"validate":  runValidate,
	"new":       runNew,
	"mail":      runMail,
	"invoices":  runInvoices,
	"budget":    runBudget,
	"actuals":   runActuals,
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		return runHelp(args)
	}

	name := args[0]
	if name == "-h" || name == "--help" {
		return runHelp(args)
	}

	cmd, ok := commands[name]
	if !ok {
		fmt.Fprintf(os.Stderr, "pocket-cfo-ctl: unknown command %q\n", name)
		fmt.Fprintln(os.Stderr, "Run 'pocket-cfo-ctl help' for usage.")
		return 1
	}
	return cmd(args[1:])
}

func runHelp(_ []string) int {
	fmt.Println("pocket-cfo-ctl — invoicing pipeline CLI")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  pocket-cfo-ctl <command> [arguments]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  help        show this help message")
	fmt.Println("  render      render invoice PDFs (see 'render -h')")
	fmt.Println("  translate   fill missing Bulgarian text on draft invoices via DeepL")
	fmt.Println("  new         write the next draft invoice for a client, continued from its")
	fmt.Println("              most recent invoice ('new [--date YYYY-MM-DD] <recipient-number>')")
	fmt.Println("  mail        print the email an issued invoice goes out with, as JSON: to")
	fmt.Println("              (billing_email), cc, subject and body from the client's invoice_mail")
	fmt.Println("              template, and the PDF's path ('mail <INV-number>'; exit 3 while the")
	fmt.Println("              PDF is not rendered yet)")
	fmt.Println("  delete      delete a draft invoice and its build artifacts (see 'delete -h')")
	fmt.Println("  prune       remove build/*-DRAFT.pdf relics whose JSON no longer exists (see 'prune -h')")
	fmt.Println("  validate    validate a data checkout — recipients, invoices, issuer.json,")
	fmt.Println("              users.json, budget.json, accounts.json, actuals and the sibling")
	fmt.Println("              catalog/notes.json — against their schemas and the ARCHITECTURE.md")
	fmt.Println("              §4.3 rules: gapless numbering, filename vs number, date ordering,")
	fmt.Println("              complete translations, the mandatory legal wording, and that the")
	fmt.Println("              stored tax regime matches the two parties ('validate [dir]', default data)")
	fmt.Println("  invoices    invoices extract-paid [dir] — one-time migration moving `paid` out of")
	fmt.Println("              the invoice files into paid-invoices.json, dropping `annulment`")
	fmt.Println("  budget      budget ids [dir] [--dry-run] — fill a stable id into every budget.json")
	fmt.Println("              category that lacks one; idempotent, safe to re-run")
	fmt.Println("  actuals     actuals validate|status|categories [dir] — check recorded spending;")
	fmt.Println("              validate --base-ref REF also refuses to let committed data vanish")
	fmt.Println()
	fmt.Println("Planned (not yet implemented):")
	for _, c := range plannedCommands {
		fmt.Printf("  %-10s  %s\n", c.name, c.desc)
	}
	return 0
}

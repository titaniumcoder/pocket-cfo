# Security

## Purpose

Keeping what I send and see safe from other sites, and from somebody between the app and my browser.

- Tests: [https_test.go](../../internal/app/https_test.go), [forms_test.go](../../internal/app/forms_test.go),
  [headers_test.go](../../internal/app/headers_test.go)
- Plans: [HTTPS only](../plans/https-only.md), [safe forms and cookies](../plans/safe-forms-and-cookies.md),
  [security headers](../plans/security-headers.md)

## Requirements

### Requirement: HTTPS only
The live app MUST tell my browser to use only HTTPS, for its own address and no other.

#### Scenario: The live app tells my browser to use only HTTPS for one year
- **GIVEN** the app runs with its https address
- **WHEN** I open the start page, the component page, an address that does not exist and the stylesheet, also
  without a login, I log in and out, and a login fails
- **THEN** every answer tells the browser to use only HTTPS for one year

#### Scenario: The rule is only for the address of the app
- **GIVEN** the app runs with its https address
- **WHEN** I open pages, an address that does not exist and the stylesheet, I log in and out, and a login
  fails
- **THEN** the rule is for this address only
- **AND** it does not reach other addresses (`includeSubDomains`), and does not ask to be built into browsers
  (`preload`)

#### Scenario: On my own computer the app stays on HTTP
- **GIVEN** the app runs with an http address
- **WHEN** I open pages, an address that does not exist and the stylesheet, I log in and out, and a login
  fails
- **THEN** no answer tells the browser to use HTTPS

### Requirement: Forms from other sites
The app MUST accept forms only from its own pages.

#### Scenario: Another site cannot log me out
- **GIVEN** I am logged in on the live app
- **WHEN** I press a button on a page of another site, or of another app under titaniumcoder.com. It sends the
  "Log out" form.
- **THEN** I see "Form not accepted"
- **AND** I am not logged out

#### Scenario: Another site cannot send a form in my name
- **GIVEN** I use the live app, with and without a login
- **WHEN** a page of another site sends a form to the login, to a page and to an address that does not exist
- **THEN** each time I see "Form not accepted"

#### Scenario: On the live address my own forms work
- **GIVEN** the app runs with HTTPS, behind a proxy
- **WHEN** I open a page, log in and log out
- **THEN** I get to my page, and after "Log out" I need a login again

#### Scenario: In an older browser my own forms work, and those of other sites do not
- **GIVEN** my browser only says which site a form comes from (`Origin`)
- **WHEN** "Log in" and "Log out" are sent from the app and from other sites
- **THEN** from the app they work. From elsewhere they are refused, and no cookie changes.

#### Scenario: A refused form shows a page of Pocket CFO that leads back
- **GIVEN** I am logged in, on a desktop or a phone, in light or dark mode
- **WHEN** another app sends a form in my name, and I click "Back to the start"
- **THEN** all text has a contrast of at least 4.5:1, large text at least 3:1, and the focus ring at least
  3:1. I reach every link by keyboard and see where I am. The automatic accessibility check finds no problem.
  Nothing is cut off with large text. After the click I am on the start page.

### Requirement: What a page may load and do
A page MUST load and do only what the app itself has put there, and no other site may show it.

#### Scenario: Every answer of the app carries the security headers
- **GIVEN** the app runs
- **WHEN** I open pages, an address that does not exist and the stylesheet, with and without a login, I log in
  and out, a login ends well, and WorkOS refuses one
- **THEN** every answer carries every header in the table of the [security headers
  plan](../plans/security-headers.md), with its value

#### Scenario: My browser blocks nothing of the app itself
- **GIVEN** I use Pocket CFO
- **WHEN** I open every page, log in and log out
- **THEN** every page looks as it should
- **AND** the browser does not block anything

#### Scenario: A script or style that somebody smuggles into a page does nothing
- **GIVEN** somebody manages to put scripts and styles into a page, written into it or from another site
- **WHEN** I open the page
- **THEN** none of them has an effect

#### Scenario: A script cannot turn text into parts of the page
- **GIVEN** I am on a page
- **WHEN** a script tries to add text as HTML
- **THEN** the browser refuses

#### Scenario: A form on my pages cannot be sent to another site
- **GIVEN** somebody manages to put a form into a page that sends to another site
- **WHEN** I press its button
- **THEN** I stay on the page
- **AND** the other site does not get the form

#### Scenario: Another site cannot show my app inside its page
- **GIVEN** another site has a page with a frame for Pocket CFO
- **WHEN** I open that page
- **THEN** the frame does not show the app

#### Scenario: A stylesheet that was changed on the way is not used
- **GIVEN** somebody changes the stylesheet between the app and my browser
- **WHEN** I open the app
- **THEN** the changed stylesheet has no effect

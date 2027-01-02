# Auth

## Purpose

Who I am and what I may see: logging in and out, getting back to the page I wanted, and refusing logins
that are not mine.

- Tests: [auth_test.go](../../internal/auth/auth_test.go), [users_test.go](../../internal/auth/users_test.go), [headers_test.go](../../internal/app/headers_test.go),
  [forms_test.go](../../internal/app/forms_test.go), [layout_test.go](../../internal/app/layout_test.go),
  [notfound_test.go](../../internal/app/notfound_test.go)
- Plans: [login redirect and back](../plans/login-redirect.md), [security headers](../plans/security-headers.md),
  [safe forms and cookies](../plans/safe-forms-and-cookies.md), [page layout](../plans/page-layout.md),
  [not found page](../plans/not-found-page.md), [database](../plans/database.md)

## Requirements

### Requirement: Every page needs a login
Every address MUST show the login page to someone who is not logged in, unless it is public.

#### Scenario: Every address needs a login, unless it is public
- **GIVEN** I am not logged in
- **WHEN** I open the component page, and an address that does not exist
- **THEN** each shows the login page
- **AND** without a login, the start page opens and shows "Log in", and the stylesheet opens too

#### Scenario: A form sent without a login does nothing
- **GIVEN** I am not logged in
- **WHEN** I send a form of the app to a page that needs a login
- **THEN** I see the login page
- **AND** after logging in, I am on the start page
- **AND** the form is not carried out, now or after the login

#### Scenario: Without a login, an address that does not exist shows the login page first
- **GIVEN** I am not logged in
- **WHEN** I open `/does/not/exist` and log in
- **THEN** I first see the login page, then "Page not found"
- **AND** I cannot tell before the login that the address does not exist

### Requirement: Back to the page I wanted
After the login, the app MUST lead me to the page I wanted, and never to another site.

#### Scenario: After logging in I am on the page I wanted
- **GIVEN** I am not logged in
- **WHEN** I open the component page with `?from=mail` at the end, click "Log in" and log in
- **THEN** I first see the login page, then the component page, still with `?from=mail`

#### Scenario: When my login has expired, I log in and go on
- **GIVEN** I logged in more than 24 hours ago
- **WHEN** I open the component page and log in again
- **THEN** I first see the login page, then the component page

#### Scenario: The way back never leads to another site
- **GIVEN** somebody prepares a login that should lead to example.com afterwards, written in different
  ways, such as `https://example.com`, `//example.com` and `/\example.com`
- **WHEN** I log in with it
- **THEN** I am on the start page of Pocket CFO
- **AND** I am not on another site

#### Scenario: After opening /login or /logout directly, I log in and am on the start page
- **GIVEN** I am not logged in
- **WHEN** I open `/login`, or `/logout`, as if it were a page, and log in
- **THEN** I first see the login page, then the start page
- **AND** "Not found" is not shown

#### Scenario: When I am logged in and open /login, I am on the start page
- **GIVEN** I am logged in
- **WHEN** I open `/login`
- **THEN** I see the start page with my data
- **AND** "Page not found" and the login page are not shown

### Requirement: Failed and foreign logins
The app MUST NOT log me in when WorkOS refuses the login or when it was not started in this browser, or
when another app set the cookie.

#### Scenario: When the login fails, I can try again and still get to my page
- **GIVEN** I opened the component page and clicked "Log in", but WorkOS refuses the login
- **WHEN** I come back, see "The login did not work. Please try again." and log in again
- **THEN** I am on the component page
- **AND** I am not logged in after the refused attempt

#### Scenario: A login that was not started in this browser is refused
- **GIVEN** I am not logged in, and I did not click "Log in"
- **WHEN** I open a link that ends a login, such as one that somebody sent me
- **THEN** I see the login page with "This login has expired. Please log in again."
- **AND** I am not logged in

#### Scenario: A cookie that another app planted does not log me in
- **GIVEN** another app under titaniumcoder.com sets cookies for all of titaniumcoder.com, with somebody
  else's login and a started login
- **WHEN** I open Pocket CFO, follow the link that would finish that login, and log in
- **THEN** I first see the login page. The link says the login has expired. After my login I see my own data.
- **AND** I am not in somebody else's account

### Requirement: Log in with WorkOS and log out
Logging in MUST work through the login page of WorkOS. Logging out MUST work on every page, end the login at
WorkOS too, and leave nothing of the app in the browser.

#### Scenario: Log in and log out work when WorkOS leads me through its login page
- **GIVEN** WorkOS sends me on to its login page, which has another address, as live and as on my own computer
- **WHEN** I log in, log out, and log in again while WorkOS still knows me
- **THEN** each time I arrive where I should

#### Scenario: I can log out from every page
- **GIVEN** I am logged in and on any page, also the not found page
- **WHEN** I click "Log out" in the top bar
- **THEN** I am logged out of Pocket CFO and of WorkOS. The start page shows "Log in".

#### Scenario: After I log out, nothing that the app stored stays in my browser
- **GIVEN** the app has stored something in the browser, and there is another cookie
- **WHEN** I log out
- **THEN** what the app stored is gone
- **AND** the other cookie is not deleted

### Requirement: Who logs in is a user
The app MUST save everyone who logs in as a user, once. WorkOS decides who may log in.

#### Scenario: When I log in for the first time, I am saved as a user
- **GIVEN** I am not a user yet, and WorkOS knows my email address, my name and my picture
- **WHEN** I log in
- **THEN** I am saved with my email address, the address of my picture and the time of this login
- **AND** my name is not taken over from WorkOS

#### Scenario: When I log in again, I am still the same user
- **GIVEN** I logged in once and logged out, and my email address and my picture at WorkOS have changed since
- **WHEN** I log in again
- **THEN** I am there only once
- **AND** my email address and the address of my picture are the new ones
- **AND** the time of my last login is the time of this login

#### Scenario: Someone without a picture can log in and is saved
- **GIVEN** WorkOS knows only my email address
- **WHEN** I log in
- **THEN** I see the start page
- **AND** I am saved without a picture

### Requirement: The login cookies
The cookies of a login MUST belong to the address of the app alone.

#### Scenario: The cookies of the live app belong to its address alone
- **GIVEN** the app runs with HTTPS
- **WHEN** I log in
- **THEN** each cookie, during and after the login, is for this address only, hidden from scripts and sent
  only over HTTPS

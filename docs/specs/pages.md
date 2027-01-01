# Pages

## Purpose

What every page has around its content, and what I see at an address that does not exist.

- Tests: [layout_test.go](../../internal/app/layout_test.go),
  [notfound_test.go](../../internal/app/notfound_test.go)
- Plans: [page layout](../plans/page-layout.md), [not found page](../plans/not-found-page.md)

## Requirements

### Requirement: The top bar
Every page after the login MUST have the top bar, and the login page MUST NOT have it.

#### Scenario: Every page after the login has the top bar
- **GIVEN** I am logged in as Ada Dunn
- **WHEN** I open the start page, and the component page
- **THEN** both show "Pocket CFO", my initials "AD" and the button to log out at the top. On a phone, the
  button is only an icon.

#### Scenario: The product name leads to the start
- **GIVEN** I am logged in and on the component page
- **WHEN** I click "Pocket CFO"
- **THEN** I am on the start page

#### Scenario: The login page has no top bar
- **GIVEN** I am not logged in
- **WHEN** I open the app
- **THEN** I see only the card with "Log in"
- **AND** "Log out" and initials are not shown

#### Scenario: Someone without a name has an initial too
- **GIVEN** WorkOS knows only my email address, ada@example.com
- **WHEN** I log in
- **THEN** the top bar shows "A"

#### Scenario: The automatic accessibility check also runs at phone width
- **GIVEN** the screen is as narrow as a phone, in light and in dark mode
- **WHEN** the check runs on the login page, the start page and the component page
- **THEN** it finds nothing

### Requirement: "Log out" on the phone
On a phone, the button to log out MUST be only an icon, and its name MUST be there for everybody.

#### Scenario: On the phone, "Log out" is only an icon, and the text appears as a tooltip
- **GIVEN** I am logged in, on a screen as narrow as a phone
- **WHEN** I look at the top bar, then point at the icon, then reach it by keyboard
- **THEN** at first there is only the icon. Each time I point at it or reach it, "Log out" appears, and it
  goes away when I leave.

#### Scenario: A screen reader says "Log out" on the phone too
- **GIVEN** I am logged in, on a screen as narrow as a phone
- **WHEN** a screen reader reaches the icon in the top bar
- **THEN** it is announced as a button named "Log out"

### Requirement: Addresses that lead nowhere
An address that does not exist or accepts no form MUST show our own page, which leads back to the start.

#### Scenario: An address that does not exist shows our own page
- **GIVEN** I am logged in as Ada Dunn
- **WHEN** I open `/does/not/exist`
- **THEN** I see "Page not found" and the top bar with my initials "AD". The browser is told "not found"
  (404).

#### Scenario: From the not found page I get back to the start
- **GIVEN** I am logged in and on the not found page
- **WHEN** I click "Back to the start"
- **THEN** I am on the start page

#### Scenario: The not found page is readable, accessible and usable by keyboard
- **GIVEN** I am logged in, on a desktop or a phone, in light or dark mode
- **WHEN** I open `/does/not/exist`
- **THEN** all text has a contrast of at least 4.5:1, large text at least 3:1, and borders of controls and the
  focus ring at least 3:1. The automatic accessibility check finds no problem. I reach every link and button
  by keyboard and see where I am. Nothing is cut off with large text.

#### Scenario: The not found page fits on the screen without scrolling
- **GIVEN** I am logged in, on a desktop or a phone
- **WHEN** I open `/does/not/exist`
- **THEN** I see the whole page at once, without scrolling

#### Scenario: A form sent to an address that does not accept one shows the not found page
- **GIVEN** I am logged in
- **WHEN** a form is sent to the component page, which accepts none
- **THEN** I see "Page not found" with the top bar

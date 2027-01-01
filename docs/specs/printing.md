# Printing

## Purpose

What a page of the app looks like on paper.

- Tests: [print_test.go](../../internal/ui/print_test.go)
- Plans: [print stylesheet](../plans/print-stylesheet.md)

## Requirements

### Requirement: What is on paper
Paper MUST show the content of a page, always light, and clear without colours.

#### Scenario: On paper everything is light, whatever mode the app is in
- **GIVEN** my system is in dark mode, or I chose dark mode
- **WHEN** I print a page of the app
- **THEN** dark text on white paper, on every page

#### Scenario: On paper there are no menus and no buttons
- **GIVEN** I am on any page, before or after the login
- **WHEN** I print it
- **THEN** I see the content of the page
- **AND** the top bar, buttons, tooltips and "Back to the start" are not printed

#### Scenario: The component page prints each component once
- **GIVEN** I am logged in
- **WHEN** I print the component page
- **THEN** each component is there once

#### Scenario: A status, a total and a message are clear without colours
- **GIVEN** I print in black and white, without background colours
- **WHEN** I read the page
- **THEN** each status badge has its word and a frame. Each net row says what it is and has its sign. The
  three kinds of message have three different signs.

### Requirement: Page size and page breaks
A page MUST print on A4, and what belongs together MUST stay together.

#### Scenario: A printed page is A4 with a margin on all sides
- **GIVEN** a page with a long table
- **WHEN** I print it
- **THEN** every page is A4, and nothing of the table is in the margin

#### Scenario: A long table repeats its headings on each page and keeps every row whole
- **GIVEN** a table is longer than a page, and its rows have several lines
- **WHEN** I print it
- **THEN** each page with rows of the table has the column headings. Each row is on one page.

#### Scenario: The total of a table is never alone on a page
- **GIVEN** a long table ends near the end of a page
- **WHEN** I print it
- **THEN** the total is on the same page as the last row

#### Scenario: A heading is never left alone at the end of a page
- **GIVEN** a heading or the title of a table is near the end of a page
- **WHEN** I print it
- **THEN** what follows it is on the same page

#### Scenario: A narrow screen or large text does not give the phone layout on paper
- **GIVEN** I use a phone and have set large text
- **WHEN** I print a page with a table
- **THEN** the table has its headings above and each row side by side

### Requirement: The print stylesheet
A changed print stylesheet MUST NOT be used.

#### Scenario: A print stylesheet that was changed on the way is not used
- **GIVEN** somebody changes the print stylesheet between the app and my browser
- **WHEN** I open the app
- **THEN** the changed stylesheet has no effect

# Components

## Purpose

What the pages are made of: how it looks, and that everybody can read and use it.

- Tests: [ui_test.go](../../internal/ui/ui_test.go),
  [components_test.go](../../internal/ui/components_test.go),
  [messages_test.go](../../internal/ui/messages_test.go)
- Plans: [stylesheet](../plans/stylesheet.md), [remaining components](../plans/remaining-components.md)

## Requirements

### Requirement: Readable, accessible and usable by keyboard
Everything MUST be readable in light and dark mode, accessible, and usable without a mouse.

#### Scenario: Everything on the component page is readable
- **GIVEN** I am logged in
- **WHEN** I open the component page
- **THEN** all text has a contrast of at least 4.5:1, large text at least 3:1, and borders of controls and the
  focus ring at least 3:1. This holds in light and in dark mode, and for every state of every component.
- **AND** a text whose contrast cannot be measured does not count as passed

#### Scenario: The component page is accessible
- **GIVEN** I am logged in
- **WHEN** I open the component page, in light and in dark mode
- **THEN** the automatic accessibility check finds no problem
- **AND** no rule is switched off to make the check pass

#### Scenario: The app's own pages are readable and accessible too
- **GIVEN** I use the app in light or in dark mode
- **WHEN** I open the login page, and the start page after logging in
- **THEN** on both, all text has a contrast of at least 4.5:1, large text at least 3:1, and borders of
  controls and the focus ring at least 3:1. The automatic accessibility check finds no problem.

#### Scenario: The login page with an error message is readable and accessible too
- **GIVEN** my login did not work. I use light or dark mode.
- **WHEN** I am sent back to the login page, which shows an error message
- **THEN** all text has a contrast of at least 4.5:1, large text at least 3:1, and borders of controls and the
  focus ring at least 3:1. The automatic accessibility check finds no problem.

#### Scenario: Everything can be used by keyboard
- **GIVEN** I use the app without a mouse
- **WHEN** I go through a page with the Tab key
- **THEN** I reach every link and button, and always see where I am

### Requirement: Sizes
Sizes MUST grow with the text that I have set.

#### Scenario: Large text breaks nothing
- **GIVEN** I use a phone and have set the text to 200 %
- **WHEN** I open a page
- **THEN** nothing is cut off, and I do not have to scroll sideways

#### Scenario: No fixed distances
- **GIVEN** the web stylesheet is finished
- **WHEN** it is checked for fixed sizes
- **THEN** they appear only where a variable gets its value, or in the condition for a screen width. Such a
  width is relative and is one of those named in `DESIGN.md`.

### Requirement: The component page
The component page MUST show every component in light and in dark mode.

#### Scenario: The component page shows light and dark, whatever the system setting is
- **GIVEN** I am logged in. My system is set to light, or to dark.
- **WHEN** I open the component page
- **THEN** I see one part in light mode and one in dark mode, the same with both settings

### Requirement: Form fields
A field MUST say what it is for and what is wrong with it.

#### Scenario: A screen reader says what a field is for and what is wrong with it
- **GIVEN** I am logged in and use a screen reader. A field has a help text and an error.
- **WHEN** I go to the field
- **THEN** I hear its label, the help text, the error and that the value is wrong. I see the error with a sign
  below the field.
- **AND** a field without an error is not announced as wrong

#### Scenario: A click on a label puts the cursor into its field
- **GIVEN** I am logged in and on the component page
- **WHEN** I click the label of a field
- **THEN** I can type into that field
- **AND** the cursor does not land in the field of the other mode

#### Scenario: A field with an error has a red border, also when reached by keyboard
- **GIVEN** a field has an error, in light or dark mode
- **WHEN** I look at it, then go into it
- **THEN** its border is red. With the keyboard ring around it, I still see the red border.
- **AND** a field without an error does not have a red border

### Requirement: Tables
A table MUST be easy to read on a desktop and on a phone.

#### Scenario: On a desktop, amounts stand under their heading and line up on the right
- **GIVEN** I am logged in on a desktop
- **WHEN** I look at a table with amounts
- **THEN** all amounts and the heading "Amount" end at the same place

#### Scenario: On a phone, each row of a table is a block that names its values
- **GIVEN** I am logged in on a phone
- **WHEN** I look at a table of invoices
- **THEN** each invoice is a block. Every value has the name of its column beside it. I do not have to scroll
  sideways.

### Requirement: Status badges
A status MUST be clear without its colour.

#### Scenario: A status badge says its status in words
- **GIVEN** I am logged in. There are invoices that are draft, issued, paid and overdue.
- **WHEN** I look at the table
- **THEN** I read "Draft", "Issued", "Paid" and "Overdue"
- **AND** it is not only the colour that tells them apart

### Requirement: Messages
A message MUST say what kind it is, and MUST NOT get in the way of what I am doing.

#### Scenario: A message says what kind it is, also to a screen reader
- **GIVEN** I am logged in. I see the page, or I use a screen reader.
- **WHEN** I read a message
- **THEN** I see its sign and its text. A screen reader finds the kind by name: success, warning or error. An
  error is marked as an alert.

#### Scenario: I close a message with its button
- **GIVEN** I am logged in. A success, a warning and an error are shown.
- **WHEN** I click the close button of each
- **THEN** that message is gone, the others stay. The button is at least 2.5rem high and wide and is called
  "Close message". A success still disappears after I closed the others.
- **AND** a double-click does not close two messages

#### Scenario: After I close a message by keyboard, I go on from where it was
- **GIVEN** I use the app without a mouse
- **WHEN** I close the middle message, then the others. Another time I hold Enter, and another time I close
  after the success has disappeared.
- **THEN** I am on the button of the next message, or of the one before, and it can be seen. After the last
  one I am at the start of the content, and Tab leads to the first link there.
- **AND** holding Enter does not close more than one message

#### Scenario: A success message disappears by itself, warnings and errors stay
- **GIVEN** a success, a warning and an error are shown
- **WHEN** I wait 10 seconds
- **THEN** after 5 seconds all are there. After 10 seconds the success is gone.
- **AND** the warning and the error do not disappear

#### Scenario: A message does not disappear while I am on it
- **GIVEN** a success message is shown
- **WHEN** I keep the mouse on it, or the keyboard focus in it, longer than its time. Then I leave it.
- **THEN** it stays while I am on it, and disappears afterwards

#### Scenario: With less motion asked for, a message is just there and still goes away
- **GIVEN** my system asks for less motion
- **WHEN** a page with messages appears
- **THEN** they do not fade in. The success still disappears.

#### Scenario: Without JavaScript, or when the script does not arrive, a message has no button that does nothing
- **GIVEN** JavaScript is off in my browser, or the browser refuses the script
- **WHEN** a page with messages appears
- **THEN** I see the messages without a close button. The success still disappears.

#### Scenario: Messages float over the page and move nothing in it
- **GIVEN** I am on a desktop, or on a phone, also with the text set to 200 %
- **WHEN** a page with messages appears. I scroll, and I close them.
- **THEN** on the desktop the messages are at the top right, below the top bar. On the phone they are at the
  bottom, as wide as the screen. One lies below the other, and they stay on the screen when I scroll. The top
  bar and every message can be used. On the desktop I can click the page beside a message. A tooltip of the
  top bar lies above the messages.
- **AND** nothing in the page moves when a message comes or goes

#### Scenario: A success that has disappeared leaves no gap, and nothing moves while I am on a message
- **GIVEN** a success, a warning and an error are shown
- **WHEN** I keep the mouse or the keyboard on the warning until the success has disappeared. Then I leave.
  Another time, on a phone, the success is below the warning.
- **THEN** the warning stays where it is. After I left, it moves up to where the success was, on the phone
  down.
- **AND** a message does not move under my mouse or my keyboard

#### Scenario: What I reach by keyboard further down is not hidden under a message
- **GIVEN** I have scrolled down, and a field lies behind a message
- **WHEN** I go to the field by keyboard. Another time I go back through the messages with Shift+Tab, and I
  type into a field that I clicked near a message, on a desktop and on a phone.
- **THEN** I can see the field, and the button of each message I am on
- **AND** going to the button of a message does not scroll the page, and typing does not make it jump

# Switch between light and dark mode

- **Status**: built, waiting for the owner's review
- **Card**: TIT-39 in Linear, part of TIT-5
- **Needs**: TIT-29 (done), TIT-34 and TIT-35 (built, not merged)

## Goal

The user chooses light, dark or the system setting inside the app, quickly enough to do it during a
presentation.

## What a user notices

- The top bar has three small buttons after "Log out": a sun (light), a moon (dark) and a screen
  (system setting). The chosen one is filled and has a line below its icon.
- One press changes the colours. The user stays on the same page.
- The system setting is chosen until the user picks another one, and can be picked again.
- The choice stays after closing the browser and after logging out. It belongs to this browser.
- The page arrives in the chosen mode. There is no flash of the other one.
- The login page and all other pages use the choice. Only the top bar has the buttons.

## How it works

- The buttons are a form. It sends the choice to `/color-scheme`, which keeps it in a cookie and
  leads back to the page. No script.
- The cookie is `__Host-color_scheme` on the live app and `color_scheme` on localhost. It is hidden
  from scripts, `SameSite=Lax`, and lasts one year. "System setting" deletes it.
- The server reads the cookie for every request and writes the mode into the page:
  `<html data-color-scheme="dark">` and `<meta name="color-scheme" content="dark">`. With the system
  setting the first is missing and the second says `light dark`.
- The stylesheet turns the mark into `color-scheme`, which every colour follows.
- The way back is checked like the one after a login: it never leaves the app. The check moved from
  the login to `internal/ui`, so both use it.
- Only `light`, `dark` and `system` are accepted. Anything else changes nothing.

## Decided in this card

Each point is open to change by the owner.

- **In the top bar, not in a settings page.** The card wants quick switching, and there is no
  settings page.
- **Three buttons, not one button that goes round.** Every mode is one press away, and all choices
  are visible.
- **After "Log out".** The keyboard reaches "Log out" as before, and an existing test stays as it is.
- **This browser only.** All devices needs the database (TIT-7).
- **A cookie.** The server knows the mode before it sends the page, and "Log out" does not clear
  cookies.
- **One year**, counted from the last choice. Chrome keeps a cookie for 400 days at most. After a
  year the system setting is back.
- **"Log out" keeps the choice.** It is not about the person's data.
- **The address of the switch works without a login.** So a tab whose login has expired still
  switches, and leads back to its page after the next login. It only stores a choice in this browser,
  and forms from other sites are refused. The buttons are still only in the top bar. This is an
  exception to "every address needs a login".
- **A tooltip of the browser** (`title`) names each button for the mouse. The tooltip of "Log out" is
  not reused.
- **On a phone the bar has two rows**: the product name, and below it the controls on the right.

## Limits

- A form sent from a completely different site shows "Form not accepted" in the system setting. The
  browser does not send the cookie along then.
- Other open tabs change when they load their next page.
- Switching loads the page again. The keyboard starts at the top again.
- Each press adds a step to the browser history. "Back" then shows the same page again. Without
  scripts we accept this.

## What later cards must know

- Switching loads the page again, so text typed into a form is lost. A card with long forms has to
  think about this.
- A page gets the mode by itself when it is shown with `Pages.Show`. A page with the top bar passes
  `ui.NewBar`.
- Printing (TIT-40) must override `data-color-scheme`, and leave out the switch.

## What is not built

- Nothing is saved for the user on the server.
- No keyboard shortcut.
- No new library.

## Test spec

Proposed by the agent. The owner confirms or changes them in the review; nothing is merged before.
No second company, because there is no real data yet.

> **Title:** Until I choose, the app follows my system setting
> **Situation:** I am logged in and have never chosen a mode.
> **Action:** I open the app with my system in light mode, then in dark mode.
> **Expected:** The app is light, then dark. "System setting" is marked.

> **Title:** In the top bar I switch between light and dark with one press, and stay on my page
> **Situation:** I am on a page, also one with an address that has a question mark.
> **Action:** I press "Dark", then "Light".
> **Expected:** Each time the page changes its colours, marks my choice, and I am on the same page.
> It stays so when my system changes. A page that I go back to is in my choice too.

> **Title:** I can always go back to the system setting
> **Situation:** I have chosen dark. My system is light.
> **Action:** I press "System setting".
> **Expected:** The app is light, and follows my system again.

> **Title:** After my login has expired, the switch still works and I come back to my page
> **Situation:** The component page has been open for more than 24 hours. My system is light.
> **Action:** I press "Dark", and log in.
> **Expected:** The login page is dark. After logging in I am on the component page, in dark mode.

> **Title:** My choice is still there after I close the browser
> **Situation:** I have chosen dark. My system is light.
> **Action:** I close the browser, open it again, log out and log in.
> **Expected:** The app is dark every time.

> **Title:** Every page is shown in the mode I chose
> **Situation:** I have chosen dark on a light system, or light on a dark one, on the live app.
> **Action:** I see the start page, the not found page, "Form not accepted" after a form of another
> app under titaniumcoder.com, the login page, and the login page with an error.
> **Expected:** Each is in the chosen mode.

> **Title:** The page arrives in my mode, without a flash of the other one
> **Situation:** I have chosen a mode that my system does not have.
> **Action:** I open a page, and its stylesheet is not there yet.
> **Expected:** The empty page already has the chosen mode.

> **Title:** The switch works by keyboard and tells a screen reader what is chosen
> **Situation:** I am logged in, on a desktop or a phone.
> **Action:** I reach "Dark" with the Tab key and press Enter, or the space bar.
> **Expected:** The app is dark. A screen reader hears a group "Colour mode" with three buttons, and
> which one is pressed. The pressed one also has a line, so colour is not the only sign. A mouse
> that rests on a button shows its name.

> **Title:** In the chosen mode the switch is easy to hit and everything stays readable
> **Situation:** I am on a desktop or a phone, and have chosen the other mode than my system.
> **Action:** I look at the start page, also with large text on the phone.
> **Expected:** Each button is at least 2.5rem wide and high. The page passes the checks for
> contrast, accessibility and keyboard, and nothing is cut off.

> **Title:** The component page shows light and dark, whatever I chose
> **Situation:** I have chosen light, dark or the system setting.
> **Action:** I open the component page and press the buttons of its example bars.
> **Expected:** It shows one light and one dark part. The examples change nothing.

> **Title:** Switching never leads to another site
> **Situation:** Somebody changed where the switch leads back to.
> **Action:** I press a button.
> **Expected:** I am on the start page of Pocket CFO.

> **Title:** Nothing but light, dark and the system setting can be chosen
> **Situation:** I have chosen dark.
> **Action:** Another value is sent, or my browser holds a made-up one.
> **Expected:** The made-up value has no effect.

> **Title:** On the live address, another app cannot choose the mode for me
> **Situation:** Another app under titaniumcoder.com sets cookies for all of titaniumcoder.com.
> **Action:** I open Pocket CFO and choose a mode.
> **Expected:** The planted cookies have no effect. My choice is kept for this address only, for one
> year, hidden from scripts and sent only over HTTPS.

## Checklist on the live app

For the owner, after the merge, in Safari, Safari on the iPhone and Firefox.

- [ ] Press each button: the colours change at once, without a flash.
- [ ] Close the browser and open it again: the choice is still there.

## Subtasks

- [x] 1. The switch, the cookie, the proposed tests
- [ ] 2. Owner's review of this plan, the test spec and the code
- [ ] 3. The checklist

## Open questions

- Is the bar with two rows on a phone fine, or should the switch move elsewhere there?
- Should the choice later follow the user to all devices (TIT-7)?

## Progress log

- 2027-01-01 · plan and build · written and built together, as the owner asked for the whole of
  TIT-5. Each of the first twelve tests failed with one or two faults built in on purpose. This does
  not show that every fault is noticed
- 2027-01-01 · review · a fresh reviewer's findings fixed: the switch works after the login has
  expired (new proposed case); the tests notice a missing button name for the mouse and a browser
  that shows an old page after "Back"; the history limit is named

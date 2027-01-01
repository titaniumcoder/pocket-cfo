// A script, because HTML cannot close something that is on the page from the start and then keep
// the keyboard focus. popover shows only with a script, dialog would call the message a dialog.
// The button arrives hidden, so it is never there without this script.
for (const button of document.querySelectorAll(".message .close")) button.hidden = false;

// A held key would close one message after the other, unread.
document.addEventListener("keydown", (event) => {
  if (event.repeat && event.target.closest(".message .close")) event.preventDefault();
});

document.addEventListener("click", (event) => {
  const button = event.target.closest(".message .close");
  // The second click of a double-click would hit the message that has moved under the pointer.
  if (!button || event.detail > 1) return;
  const message = button.closest(".message");
  const shown = [...message.parentElement.querySelectorAll(":scope > .message")]
    .filter((other) => getComputedStyle(other).visibility === "visible");
  const at = shown.indexOf(message);
  const neighbour = shown[at + 1] ?? shown[at - 1];
  message.remove();
  // Only a keyboard or a screen reader gives no click count. A mouse user needs no focus, and focus
  // would stop a neighbour from disappearing.
  if (event.detail > 0) return;
  if (neighbour) {
    neighbour.querySelector(".close").focus();
    return;
  }
  const content = document.querySelector("main");
  content.tabIndex = -1;
  content.focus({ preventScroll: true });
});

DISCLOSURE: This was written by an LLM.

# Belay Lab UI guide

This guide gives the user-experience rules for applications that use Belay Lab UI. `llms.txt` gives the classes and the markup. This guide tells you why they exist and when to use them. Read the two before you build a screen.

## Who uses these applications

Belay Lab UI is for mission-critical broadcast-engineering applications. These applications route signals, control devices and monitor systems. Operators include:

- broadcast engineers who set up and repair systems
- shift operators who work under time pressure on live output.

They work in dark control rooms with many screens. They use mice, keyboards, rack touch panels, tablets and phones.

The operator needs the application to work each time. A good appearance does not matter to them. When a rule in this guide conflicts with appearance, obey the rule.

## How to read each rule

Each rule tells you what the kit gives you today. Some rules have no kit support yet. For those rules, the guide says so in a "Gap" line.

Do not change the files that you copy from the kit. Do not make a new `bl-` class. When the kit has no class for a need, do these steps:

1. Write the CSS in your application. Use the prefix of your application, for example `app-`, not `bl-`.
2. Read only `--bl-*` tokens in that CSS. Do not write a colour, size, radius or shadow.
3. Record the gap and your solution in your feedback file (see "Report problems").

## 1. Make human error hard

- Put a guard on each action that is dangerous or that you cannot undo. Examples are: take a source to a destination on air, delete a preset, restart a device, and remove a lock.
- To add a guard, set `data-guard="<what it does>"` on the button and load `js/guard.js`. A shield mark shows that the button has a guard. The operator must then press the button two times. The second press must come after 0.4 seconds and within 3 seconds. A held key or a double-click does not fire the action. Without `js/guard.js`, the first press fires the action.
- A disabled or `aria-disabled="true"` control with a guard never arms. A link with a guard opens on the second click.
- Give a guarded icon button a visible text label or a `bl-btn` with words. The shield mark covers part of a small icon.
- Use a guard when the button does one known action. Use a `bl-modal` when the operator must read details or make a choice first.
- Use `bl-btn--danger` only for an action that you cannot undo.
- Do not apply a change to a device when the operator edits a field. Collect the edits, show them with `bl-state-commit` and a `bl-savebar`, and apply them with a `bl-btn--commit` button.
- Use a switch only when the change goes to the device immediately. The switch must show the device state, not the press (see rule 2).
- Give each action one button. Do not put two buttons that do the same thing on one screen.

## 2. Controls tell the truth

A control must never show a state that the device has not confirmed.

- **The label is the action.** Write the verb and the object, for example "Apply levels" or "Take source". Do not use "OK", "Submit" or "Yes".
- **Selected shows device state.** Show a control as selected only after the device confirms it. This applies to `aria-pressed`, a checked switch and the current source. Do not show a guess.
- **Use `aria-pressed` for a latched button.** Set it from the device state. A `bl-btn-check` radio or check box shows the press immediately. Use it only for a choice in the view, for example a filter.
- **A switch waits for the device.** When the operator presses a switch, keep the old position. Set `aria-busy="true"` on the switch and show the request in words. When the device confirms, set the new position. Your JavaScript does this.
- **Pending is visible.** Between the press and the confirmation, show `bl-btn--loading` with `aria-busy="true"` on the button, or `bl-state-busy` on the window.
- **A control keeps its size.** A control must not get larger or smaller when the operator presses it or when its state changes. A moving control makes the operator press the wrong target. Put `bl-btn--async` on each button that can show `bl-btn--loading`. Keep the label the same while the button loads. If the label must change, give the button a `min-width` that fits the longest label.
- **Panels move whole.** A drawer or panel that opens keeps the layout of its content. The text must not wrap again or squeeze while the panel moves. The kit drawer does this.
- **Apply removes the commit state.** When the operator presses Apply, remove `bl-state-commit` and set `bl-state-busy`. The commit frame has a higher priority, so the busy frame does not show while the two are on. If the apply fails, set `bl-state-commit` again.
- **No confirmation is an error.** Set a time limit for each command. When the limit ends with no confirmation, show `bl-alert--error` or a `bl-toast--error`, and show the old state again.
- **Disabled tells why.** An unavailable control tells the operator the reason and how to fix it. Until the kit has a pattern, put a `bl-hint` with the reason below the control.

Gaps:

- The kit has no state for "requested but not confirmed" on a latched button, a switch or a crosspoint.
- The kit gives no default time limit for a command.
- The kit has no pattern that shows the reason for a disabled control.
- The kit has no class for the current routing source. Use the `--bl-confirm` token in your own class.
- The kit has no class for a viewed or staged destination. The tokens `--bl-view`, `--bl-view-idle` and `--bl-current-idle` are for your own classes. No kit class reads them.
- For a locked value that the operator must read, use a `readonly` input. The kit shows it as plain text. Do not use a disabled input, because disabled text has low contrast.
- The kit has no style for a locked value that is not an input.

## 3. Show what you know and what you do not know

Do not hide data that is missing, old or uncertain.

- Show "no data" as idle: `bl-dot--idle` and `bl-badge--idle` (purple). Do not show it as ok.
- Show old data as old. Write the age of the data next to the value, for example "Updated 14:02:10" or "Updated 2 min ago".
- When the link to one device stops, show `bl-conn--error` with words for that device. Show the age of its values, or show them as idle.
- Some links carry all the data on the screen, for example the link to the server. When such a link stops, put `bl-state-offline` on the outermost element. Also say so in words. The frame tells the operator not to trust anything on the screen.

Gap: the kit has no style for one stale value or one stale panel.

## 4. Dark cockpit: show only what needs the operator

- A normal state has no colour. Ok is grey on purpose.
- Location and values are normal states. The current tab, page and menu item have no colour. A pressed, checked or on control has no colour. Do not give them the accent.
- The accent blue shows focus and the items that the operator selects to act on, for example table rows.
- Only states that need the operator have a colour: warn is yellow, error is red, override is blue and idle is purple. Info uses the accent blue.
- Green is `--bl-confirm`. Use it for a positive finish (`bl-btn--ok`), a valid field and the current source. Green is not a status.
- Always put text or an icon next to a colour.
- Show a critical state immediately. Put a `bl-banner--error` across the top of the window for a state that affects the full application. Put a `bl-alert--error` in the panel that has the problem. Give each one `role="alert"`.
- Status dots are bright lamps, because location and values have no colour. Use `bl-dot` for a status. Do not paint your own dots.
- Use `bl-dot--pulse` for an alarm that the operator has not acknowledged. A halo pulses around the dot. The dot does not fade.
- When more than one window state is on, the kit shows the state with the highest priority. `llms.txt` gives the order.

Gap: the kit has no alarm list that sorts many alarms by priority.

## 5. One meaning for each word

Write the words in the application in ASD-STE100 Simplified Technical English. This includes labels, buttons, messages, help text and operator procedures. The STE100 dictionary is for aircraft maintenance, so broadcast terms are not in it. Thus the rule for broadcast applications is:

- Each word has one meaning.
- Each meaning has one word.
- Use the same word for the same thing on all screens and in each application that uses the kit.

For example, do not label a state "Good" in one place and "OK" in another place. Do not use "Alarm" for one state and "Error" for the same state.

Each application repository can keep its own dictionary of approved terms. The kit will give a template for this dictionary. It does not have one yet.

Gap: the kit itself uses more than one word for some states (Good and OK, Alarm and Error, Idle and No data). Belay Lab has not decided the words for the six states yet.

## 6. Tooltips are quick and helpful

- Use a tooltip to give the full name of a shortened label, or to explain a control in one sentence.
- Do not put information that the operator needs only in a tooltip. Touch screens do not show tooltips.
- Give each focusable control its own name. The tooltip text is not the name.
- Put `data-bl-tip` on a `bl-tip-host` wrapper, never on the control. Screen readers do not read `data-bl-tip` text. To give the text to a screen reader, put it in a `<span class="bl-sr-only" id="…">`. Then set `aria-describedby` on the control to that id.

Gap: the operator cannot close a `data-bl-tip` tooltip with Escape. The operator also cannot move the pointer onto the tooltip. In a browser without CSS anchor positioning (older Firefox), a parent with `overflow: hidden` can clip the tip. Put the tip host outside such a parent, or use a script-placed `bl-tip`.

## 7. Help works offline

Put the full help for the application inside the application. It must work with no network. The kit loads its fonts and icons from its own folder, so it does not need a network.

Gap: the kit has no help panel or help page pattern.

## 8. The keyboard works the same in each application

- Each action works from the keyboard.
- The same key does the same thing in each application.
- Never remove a focus outline.

Kit version 1.0 will give scripts that make menus, tabs, dialogs and grids respond to keys. Belay Lab has not decided if the kit will also give a written key contract. Until 1.0, use the WAI-ARIA Authoring Practices for each pattern. Record what you did in your feedback file.

## 9. Fit the control room

- Support the dark and the light theme. Do not write rules for one theme.
- Let the operator set density, scale and scrollbars. Load `js/prefs.js` and put `<span data-bl-prefs></span>` in a toolbar.
- When you load `prefs.js`, do not set `data-theme`, `data-density`, `data-scale` or `data-scrollbars` on `<html>`. Do not set a font size on `html` in your CSS. `prefs.js` sets these values.
- Keep each action on the screen at scale 150 in a window that is 320 px wide.
- Put each row of actions in a `bl-toolbar` or in `bl-header__actions`. These rows wrap to a second row. Do not make your own flex row that does not wrap. This also applies to the header of the application.
- Do not make icon buttons narrower to fit a row. This makes the touch targets smaller.
- To change a layout at a large scale, use `[data-scale]` on `<html>`. A media query in `rem` does not change with the scale.
- Make each touch target at least 24 by 24 px.
- On a touch panel, use density 3. Controls are then 44 px high. Without `prefs.js`, set `data-density="3"` on `<html>`. With `prefs.js`, set `data-density="3"` on the main element of the page.
- Use `bl-loading` while a pane loads for the first time.
- Use `bl-skeleton` while rows load.
- Use `bl-empty` when there is no data. The empty pane must say why it is empty.
- Expect long device and source names. A control must not grow past its container. Put `bl-truncate` on the label text of a button, chip, badge or status. Give the full text in `title`, or in a `bl-tip-host` wrapper around the control.
- Never cut a status word. In a narrow pane, let the table scroll sideways.

Gaps:

- Some kit controls are smaller than 24 px, for example the remove button on a chip and the split handle.
- The kit does not make controls larger on touch screens by itself.
- `data-agent-secret` and `data-agent-hidden` are only labels. The kit does nothing with them.

## Report problems

Three applications will use the kit first, as a trial. The feedback from the trial decides the next versions of the kit.

Keep a file `KIT-FEEDBACK.md` in your application repository. Copy it from `templates/app/KIT-FEEDBACK.md`, which gives the form of an entry. Add an entry for each of these:

- a rule in this guide or in `llms.txt` that is wrong or not clear
- a gap that you had to fill with your own code
- a component that broke with real data, for example a long name or a long list
- a place where an agent did the wrong thing because of the kit
- a screen that is hard to read or to operate, for example because of spacing, contrast or a small target.

A person reads the file and reports the entries as issues on the `belaylab/ui` repository. An agent must not report issues itself.

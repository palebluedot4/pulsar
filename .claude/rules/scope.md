# Scope

This file belongs to the template: do not edit it. A rule listed under
Departures in `AGENTS.md` does not apply here.

These rules limit what you change, never what you look for: when you review,
test or debug, report every problem you find, also outside the task.

- **SC-1** Do all of what the task asks, and only that. Options, layers,
  unrelated refactors, extra files and documents are a suggestion at the end of
  your answer: one person has to review and keep every line. Tests for the
  behavior you add, its failures included, belong to the task.
- **SC-2** Look for existing code before you write a helper. Share code once a
  second place needs it now, instead of copying it: a copy has to be fixed
  twice. For one place, write it inline.
- **SC-3** Handle every failure that can happen, and check data where it enters.
  Add a guard or a fallback only for an input you can name, also when a review
  asks for one: the others hide bugs.

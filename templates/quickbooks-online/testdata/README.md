Test fixtures for the M7.4 templates.

Inputs are synthetic records shaped after each vendor's documented API responses. Identifiers,
names and contact details are invented and scrubbed. They are NOT captured from a live vendor
sandbox: M7.4's acceptance criterion for golden files built from scrubbed real payloads is not
met until sandbox captures are supplied and replace these inputs.

Goldens are the expected canonical output, written by hand from each input's values. They are not
copied from the mapping's output, so a mapping that drifts from the intended result fails.

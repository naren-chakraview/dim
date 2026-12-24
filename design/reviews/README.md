# Reviews

One file per review of a milestone: `YYYY-MM-DD-M11.N.md`, written by the `verify-milestone` skill
(`.claude/skills/verify-milestone/`) by the rules in `REVIEW.md`.

Each file has the verdict and the commit it was verified at on lines of their own, an acceptance table,
and each issue under its own heading. Issue status is kept in the review file: when an issue is fixed,
mark it there with the date and the pull request, and add a dated recheck section if the verdict
changes. The ready gate reads the newest file for a milestone to decide whether it may merge.

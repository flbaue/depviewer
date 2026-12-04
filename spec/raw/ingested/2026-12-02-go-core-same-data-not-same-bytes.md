# Chat: the Go core writes the same data, not the same bytes

Written down by the agent on 2026-12-02, in the session that fixed the review findings of the FR-073 pull request (#33), from the maintainer's answers on 2026-12-01 and 2026-12-02. Items 10 and 11 were added on 2026-12-03, in the same pull request.

On 2026-12-01, while fixing the findings of the code review of #33:

1. Asked how malformed JSON in the architecture file should be handled, where the Java core's own reader accepts more and words its errors differently from `encoding/json`, the maintainer chose "Intended difference (Recommended)": DR-002's `encoding/json` stands and FR-073 records the difference.
2. Asked about the Java core crashing on a rule without `kind` or `level` or with a null in `edgeKinds`, the maintainer chose "Fix Java's null checks (Recommended)".
3. Asked whether a group may have the empty id `""`, which the two cores treat differently, the maintainer chose "Raise an Issue, decide later (Recommended)". The agent raised ISS-016.
4. Asked about the Java core on JDK 17 writing some numbers differently from JDK 19 and later, and about lone surrogate escapes, the maintainer chose "Intended differences (Recommended)".

On 2026-12-02, after the agent's report:

5. The maintainer wrote: "so far one of the features seams to be that the go implementation reimplements some java sdk functions for absolute exact output. I don't really think that is neccessary and makes the new go implementation more complex and it should. only the structure of output should be compatabil." and then: "more complex then it should".
6. Asked what the two cores should have in common, the maintainer chose "Same data (Recommended)": the parity check parses both outputs (the JSON, and the JSON embedded in the HTML) and compares them as values. Key order, white space and number format do not count. Exit codes must match, message wording may differ.
7. Asked how the Go core should handle odd input whose Java result comes from a JDK quirk (an emoji or a line break in a glob, `package:**.**`, a number as a group id, names outside the BMP), the maintainer chose "Go's natural way (Recommended)": the Go core does what Go does, its unit tests check it, and the parity check runs on the fixtures and valid architecture files only. The Java core stays as it is, since FR-075 deletes it.
8. Asked where the change goes, the maintainer chose "#33 now, FR-072 later (Recommended)": #33 changes the rule, switches `test/checks/dv.sh` to the data comparison and removes the JDK copying that FR-073 adds. A separate pull request removes the copying that is on `main` already.
9. Asked how to record the rule, the maintainer chose "Edit existing pages (Recommended)": FR-071 holds the rule, DR-002's confirmation says "the same data", FR-072 goes back from accepted to review, and BB-016, FR-073, FR-074 and `AGENTS.md` follow. No new decision record, since FR-075 removes the parity check.

On 2026-12-03, after the second fresh-session review of the change:

10. Asked how criterion 1 of FR-074 should read, which still asked both cores for the same text report of `check`, the maintainer chose "Same violations (Recommended)": the JSON report is compared as data, the exit code must match, and the text report must name the same violations, but its wording and layout may differ.

On 2026-12-03, during the inspect of the wiki on the same branch:

11. Asked where to state that FR-071's same-data rule replaces the identical JSON of QR-006 for the switch from the Java core to the Go core, the maintainer chose "In FR-071 (Recommended)": one sentence in FR-071, with QR-006 unchanged.

# Show the Kotlin versions without a mouse

Source: chat between the maintainer and Claude Code on 2026-12-25, during the review of the pull request of FR-164. Drafted by the agent. The answers are options the maintainer chose from the agent's questions.

## Background

A review comment on the pull request said that keyboard and touch users cannot read the Kotlin versions, because only the tooltip of the header has them. FR-164 asked for the tooltip only.

## Answers to the agent's questions

1. What should happen? → Add it to the pull request of FR-164. FR-164 changes first.
2. Is this plan approved: a new criterion in FR-164, and the visible section Scan of the overview lists the declared version, the version used, the modules and what to try, with the text of the tooltip? → Yes. The causes of an incomplete scan stay only in the tooltip.

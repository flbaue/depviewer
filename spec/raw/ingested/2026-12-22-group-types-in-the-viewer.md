# Group types in the viewer

Decision excerpt from the maintainer’s discussion of ISS-022 on 2026-12-22.

## Option 2 proposed in the chat

- Types can be assigned to architectural groups independently.
- Unassigned types inherit their file's group.
- The viewer and rule checker use the same group resolution.
- Existing saved views without type assignments continue to behave exactly as before.

## Maintainer’s answer

> Apply recommended option 2

---
id: ISS-194
type: issue
title: JvmExtractor catches only Failed, other exceptions crash with a stack trace
status: wontfix
created: 2026-12-28
updated: 2027-01-02
sources: []
related: ["[[BB-011-jvm-extractor]]", "[[CC-002-extractor-contract]]", "[[FR-148-say-how-to-complete-a-scan]]", "[[ISS-181-a-file-name-that-is-not-ascii-ends-the-scan-without-a-utf-8]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2027-01-02
---

# JvmExtractor catches only Failed, other exceptions crash with a stack trace

**What's unresolved.** The `main` method of `JvmExtractor` catches only the `Failed` exception. A `RuntimeException` from JSON parsing, file I/O, or scanning propagates as an uncaught exception with a full stack trace, violating the extractor contract's expectation of clean error reporting. Should all exceptions be caught and reported as extractor failures?

**Affects.** [[BB-011-jvm-extractor]], [[CC-002-extractor-contract]], [[FR-148-say-how-to-complete-a-scan]].

**Context / evidence.** Reviewed on 2026-12-28 at commit `06a6834`.

In [`extractors/jvm/src/depviewer/JvmExtractor.java:63-70`](https://github.com/flbaue/depviewer/blob/06a6834a4622d0e201476b28588899766faf00fe/extractors/jvm/src/depviewer/JvmExtractor.java#L63-L70):

```java
try {
    fragment = run((Map<?, ?>) Json.parse(Files.readString(Path.of(args[0]))));
} catch (Failed e) {   // e.g. no Java compiler: a note for the core's log, not a stack trace
    Log.line("java: " + e.getMessage());
    System.exit(1);
    return;
}
```

Only `Failed` (a `RuntimeException` subclass) is caught. These uncaught exceptions would produce a stack trace on stderr and exit with a non-zero code:

- `IllegalArgumentException` from `Json.parse()` on malformed request JSON
- `java.nio.file.InvalidPathException` from `Path.of()` on a malformed path in the request
- `ClassCastException` from the unchecked casts throughout `run()` (e.g. `(Map<?, ?>) request.get("options")`)
- `IndexOutOfBoundsException` from `roots.get(...)` if `sourceRoot` indexes are out of range
- `NumberFormatException` from `Integer.parseInt()` on malformed `order` or `sourceRoot` values

The extractor contract ([[CC-002-extractor-contract]]) expects errors to be reported as causes, not as JVM stack traces. The core may also misinterpret a stack trace as a crash rather than a clean failure.

**Options.**
1. Catch `RuntimeException` (or `Exception`) alongside `Failed`, log a concise message, and exit 1. (Recommended: matches the contract's error reporting.)
2. Validate the request structure up front and throw `Failed` for all malformed input. More work but gives better error messages.
3. Keep the current behaviour and document that malformed requests produce stack traces. Least work, but the output is unfriendly.

**Resolution.** Merged into [[ISS-181-a-file-name-that-is-not-ascii-ends-the-scan-without-a-utf-8]] by the maintainer on 2027-01-02. The core writes the request, so a malformed one needs a bug in the core. The `InvalidPathException` is the only one of these exceptions that has been reproduced, and the decision there replaces it with one sentence. The others keep their stack trace.

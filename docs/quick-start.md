# Quick start

From zero to "where are the cycles in my code?" in about five minutes. The reference docs are
[usage](usage.md), [languages](languages.md) and [the viewer](viewer.md).

## 1. What you need

- **The toolchain of your project's language**: a JDK 17 or newer for Java and Kotlin, for Kotlin also a
  Kotlin compiler 2.2 to 2.5 (your build's own [is found](languages.md#kotlin) after a build), Node.js
  18+ for TypeScript/JavaScript, the Dart SDK 3.11+ (or Flutter) for Dart, Go 1.26+ for Go. Languages whose
  toolchain is missing are skipped with a note (then [`check` fails](incomplete-results.md)), so a mixed repository still works. Java and Kotlin
  are the exception: without a JDK the scan stops with an error.
- **depviewer** itself: download `depviewer-<os>-<arch>` for your system from the
    [latest release](https://github.com/flbaue/depviewer/releases/latest), rename it to
  `depviewer` (`depviewer.exe` on Windows) and put it on your `PATH`. On macOS and Linux,
  `brew install flbaue/depviewer/depviewer` does all of that, and
  `brew upgrade flbaue/depviewer/depviewer` updates it. Keep the full name: since Homebrew 6, a
  formula from a third-party tap needs trust, and installing it by the full name trusts it. After `brew tap
  flbaue/depviewer`, a short `brew install depviewer` needs
  `brew trust --formula flbaue/depviewer/depviewer` first. The binaries are not signed:
  - macOS blocks a download from a browser. Run `xattr -d com.apple.quarantine depviewer` once,
    or open it once from Finder with right-click > Open. The Homebrew install needs neither.
  - Windows SmartScreen warns about an unknown publisher: choose *More info* > *Run anyway*.
  - On macOS and Linux, make a download executable: `chmod +x depviewer`.

  Or [build it yourself](#build-it-yourself).
- A browser. The viewer is a single HTML file that works offline.

The example in step 2 is `test/fixture` in the
[depviewer repository](https://github.com/flbaue/depviewer): clone it, or scan your own project right away.

## 2. Try it on the example

```sh
depviewer -o example-fixture.html --views test/fixture-architecture.json test/fixture
open example-fixture.html          # Linux: xdg-open example-fixture.html
```

This is a small Java + Kotlin project with a deliberate cycle and an
[architecture file](usage.md#checking-the-architecture): a "Layers" view with groups and three rules. So
you can see every feature before scanning your own code. The scan prints a few compile
errors, because the example has no JUnit jars. Without a Kotlin compiler it leaves the Kotlin code out.

## 3. Scan your project

```sh
depviewer -o myproject.html path/to/myproject
open myproject.html
```

- Point it at the project root. It finds Maven/Gradle source folders (`src/main/java`,
  `src/main/kotlin`, …), `package.json` folders and `pubspec.yaml` folders by itself. Several
  directories can be given at once.
- `--no-tests` leaves out test sources. `--title "My project"` sets the title shown in the viewer.
- **Java libraries**: types from libraries resolve when their jars are found. Run
  `mvn dependency:copy-dependencies` first, or pass `--cp <classpath>`. Without them, library
  references end up under *External › (unresolved)* and the scan prints a note with the number
  of compile errors; dependencies between your own classes are still found.
- When something is missing, the scan ends with a note that names the cause and what to try
  ([incomplete results](incomplete-results.md#how-to-complete-a-scan)).
- **Dart/Flutter**: run `dart pub get` / `flutter pub get` in your project first.
- **Go**: Go 1.26+ on the `PATH` (or `DEPVIEWER_GO`); run `go mod download` in modules whose dependencies are not vendored.
- Large projects take up to about a minute to scan.
- All options and what gets scanned: [usage](usage.md); per-language details: [languages](languages.md).

## 4. Read the picture

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="screenshot-dark.png">
  <img alt="The example project in the viewer: a tree of groups, packages and files on the left, dependency arcs next to it, a red one labelled Breaks 3 rules, and on the right the details with the broken rules" src="screenshot-light.png">
</picture>

- **Left:** your code as a tree: group › module › package › file › type › member. The groups come
  from the view. With a single module, a group shows its packages directly.
- **Arcs** connect rows that depend on each other. The arrow points at the dependency.
  - **Grey, left side:** downward dependency. This is the normal direction.
  - **Blue, right side:** upward dependency.
  - **Red:** a broken rule in the focus **Rules**, or an upward dependency that closes a cycle in the focus
    **Cycles**. The captions above the arcs say which. In **Cycles**, rows that are part of a cycle also get a
    red bar on their left edge.
- **Rules and Cycles:** a view with rules, like the example, opens in **Rules** and has a switch above the
  tree. Any other view, and a project without views, shows its cycles.
- **Right:** the details. They start with the broken rules, or with the cycles. Here one place, the line
  `Order.java:25`, breaks three rules.
- **Collapsed rows roll up** everything inside them: the arcs of a collapsed package are the
  dependencies of all its files.
- **Levelize** (the default sort without a rule for layers) puts every element above the elements it depends on. Lines
  between rows separate levels. In a clean design almost all arcs are grey.

## 5. Explore

| To… | Do this |
|---|---|
| Change the detail level | Groups (once you have some) · Packages · Files · Types · Members |
| Open or close one row | Click **+ / −**, or double-click the row |
| See what a row uses and what uses it | **Hover** the row to see its arcs stand out, or **click** it to hide all others |
| Go through the broken rules | Click a place in the details, then **Previous** and **Next** if there are several |
| See the cycles | Switch to **Cycles** if the view has rules. Click a cycle in the details to see only its arcs |
| See the individual references | **Click** a row or an arc. The details panel lists every reference with kind and file:line. Click one to see it in the tree |
| Find an element | Type in **Find…**, then **Enter** for the next match (**Shift+Enter** for the previous) |
| Sort differently | **Show:** As in the rules · Levelize · A–Z · Lines · Elements (lines of code / number of types and members) |
| Hide noise | In **Show**, untick **Tests** and **External** (JDK and library types); tick **Parent deps** to also see members using their own class |
| Show all arcs again | **Overview** in the details, or **Esc** |

A good first tour of the example: click `Order.java → PriceCalculator.java` in the details to see the two
references that break the rules. Press **Esc**, switch to **Cycles** and click the cycle between *Domain* and
*Service*: one of its four arcs is that same dependency. In your own project, start at **Packages**, click a
red arc, then switch to **Files** or **Types** to narrow it down.

## 6. Draw your architecture with views and groups

The physical package structure is often not how you think about the code. A **view** lets you
regroup it, for example into layers, without changing the code:

1. Click **New group**. This creates a view and an empty group, with its name ready to edit: type a
   name (e.g. *Domain*) and press **Enter**. Later, hover the group row and click **Rename**.
2. **Drag** packages, files, types or modules onto the group row, or select an element and pick a group
   in the panel. A package takes everything inside it along; a more specific assignment wins.
3. Add more groups (*Application*, *Infrastructure*, …). **+ Sub** on a group row nests groups,
   e.g. *Core* containing *Domain* and *Service*.
4. **Choose the depth Groups.** Levelize now orders your layers, and every red or blue arc between
   them is a dependency that goes against your intended architecture. Tick **Show › Only groups** to hide
   everything you have not assigned yet.

To undo an assignment, drag the element back onto an ungrouped row. Use the **⋯** menu to create,
copy, rename or delete views; keep several, e.g. one for layers and one for features.

To get rules as in the example, let `depviewer init path/to/myproject` draft an architecture file with
groups and rules from the code, and edit it ([drafting](drafting.md)). Scan with
`--views path/to/myproject/architecture.json` to see what breaks them, and run [`depviewer check`](usage.md#checking-the-architecture) in CI.

## 7. Save and share

- Views are saved in your browser automatically, per project title.
- **⋯ › Export views** writes them to a JSON file. Commit it next to your code, and embed it when
  you scan, so everyone opens the HTML with your views already in place:

  ```sh
  depviewer -o myproject.html --views myproject-views.json path/to/myproject
  ```

- The generated HTML contains everything and works offline: send it, attach it to a ticket or
  publish it as a CI artifact. It contains your class and member names, so share it like source
  code. The viewer code in it is licensed under the AGPL-3.0-or-later; keep the notice at its top. The
  license does not cover your data in it.
- `-o deps.json` writes only the data. Open it in any viewer depviewer wrote, with **⋯ › Open…** or by
  dragging the file onto the page.

## Tips

- Add `?level=0` … `?level=4` to the HTML's URL to open it at Groups, Packages, Files, Types or Members.
- Every language is resolved by its own compiler or analyzer. Details are in the [requirements wiki](../spec/).
- Something looks wrong? Please open an issue with a small snippet that reproduces it.

## Build it yourself

You need Go 1.27.4+, and a JDK 17+ for Java and Kotlin:

```sh
git clone https://github.com/flbaue/depviewer.git
cd depviewer
scripts/build.sh
build/depviewer --version
```

`scripts/build.sh` builds the binary for your machine into `build/depviewer`, like a release, with
the viewer and the extractors inside. It takes the JDK from `javac` on the `PATH`, else from
`JAVA_HOME`. Without a JDK it prints a note and builds a binary without the Java and Kotlin
extractor: that binary scans every other language and stops on a project with Java or Kotlin. The first
build downloads three Kotlin compilers (250 MB) into `build/tools`. If it cannot, it prints a note, and
the binary skips Kotlin code.
On Windows, run it in Git Bash, where it writes `build/depviewer.exe`, or in WSL, where it builds the Linux binary `build/depviewer`.

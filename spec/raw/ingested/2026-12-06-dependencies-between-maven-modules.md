# Dependencies between Maven modules

Source: chat between the maintainer and Claude Code on 2026-12-06, after the strategic product
review. The maintainer asked whether dependencies between packages of a Maven project with a parent
POM and modules with their own POMs are evaluated correctly: module a calls interface methods, the
interface is implemented in module b.

## What the agent found

A project in the scratchpad: a parent POM with the modules `api` (`interface Repo { String find(int id); }`),
`impl` (`class RepoImpl implements Repo`) and `app` (`Service.run()` calls `repo.find(1)`). The
scan gives three modules named by `artifactId` and these edges:

```
app  Service.run()  -> api  Repo.find(int)  call
app  Service.repo   -> api  Repo            uses
impl RepoImpl       -> api  Repo            implements
```

The jvm extractor compiles all modules in one javac run, so references between modules link to the
real declarations. There is no edge `app -> impl`: depviewer shows static dependencies, and `app`
depends only on the interface. The implementations of `Repo` show in its details in the viewer and
in `query dependents type:ex.api.Repo`.

Found missing:

1. The same qualified class in two modules (`ex.util.Helper` in `impl` and in `app`): javac reports
   `duplicate class: ex.util.Helper`, and one of the two loses its dependencies. Neither the docs
   nor the spec mention it.
2. depviewer does not read the dependencies the POMs declare. In the test, `app` declares no
   dependency on `api`, and the reference still resolves. So depviewer cannot show where declared
   and used module dependencies differ, nor code that would not compile with Maven.
3. A runtime view: an option that follows a call on an interface to its implementations
   (`app ⇢ impl`, dashed), to answer who is affected when `RepoImpl` changes.

## Decisions of the maintainer

The maintainer asked to capture all three, and chose in the grilling:

- Duplicates: both classes stay in the model with their own dependencies, and a reference resolves
  to the copy its module can see. Priority Should. Document the limit until it is delivered.
- Declared dependencies: read from the build files of all ecosystems (Maven, Gradle, package.json,
  pubspec.yaml).
- The viewer marks dependencies used but not declared, and declared but not used. A new rule kind
  lets `check` fail on them.
- The runtime view: off by default, a toggle in the viewer and an option of `query`. `check` never
  uses it.

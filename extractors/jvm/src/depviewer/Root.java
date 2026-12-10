package depviewer;

import java.nio.file.Path;

/** A source root the core found: its folder, the project it belongs to, its module and whether it holds tests. */
final class Root {
    final Path dir, projectDir;
    final String module;
    final boolean test;

    Root(Path dir, Path projectDir, String module, boolean test) {
        this.dir = dir; this.projectDir = projectDir; this.module = module; this.test = test;
    }
}

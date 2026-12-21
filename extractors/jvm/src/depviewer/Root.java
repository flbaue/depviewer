package depviewer;

import java.nio.file.Path;
import java.util.List;

/** A source root the core found: its folder, the project it belongs to, its module, whether it holds tests
 *  and the folders whose jars and compiled classes are its own: the project's, then any others. */
final class Root {
    final Path dir, projectDir;
    final String module;
    final boolean test;
    final List<Path> builds;

    Root(Path dir, Path projectDir, String module, boolean test, List<Path> builds) {
        this.dir = dir; this.projectDir = projectDir; this.module = module; this.test = test; this.builds = builds;
    }
}

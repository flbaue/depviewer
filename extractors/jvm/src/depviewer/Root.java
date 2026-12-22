package depviewer;

import java.nio.file.Path;
import java.util.List;

/** A source root the core found: its folder, the project it belongs to, its module, whether it holds tests
 *  and the folders whose jars and compiled classes are its own: the project's, then any others. */
final class Root {

    /** A source set of a module, src/<set>/{java,kotlin}; the set of files outside such folders is "". */
    record Place(String module, String set) { }

    final Path dir, projectDir;
    final String module;
    final boolean test;
    final List<Path> builds;
    final Place place;

    Root(Path dir, Path projectDir, String module, boolean test, List<Path> builds) {
        this.dir = dir; this.projectDir = projectDir; this.module = module; this.test = test; this.builds = builds;
        this.place = new Place(module, dir.equals(projectDir) ? "" : dir.getParent().getFileName().toString());
    }
}

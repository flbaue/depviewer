package depviewer;

/** The log of a scan, which is stderr: stdout has the fragment. */
final class Log {
    private Log() {}

    /** Writes a line. A name of the scanned code in it can have a line break, which must not start another line (CC-004). */
    static void line(String text) {
        System.err.println(text.replace('\r', ' ').replace('\n', ' '));
    }
}

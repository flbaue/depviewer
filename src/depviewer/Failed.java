package depviewer;

/** A run that cannot go on; the message is meant for the user. */
final class Failed extends RuntimeException {
    private static final long serialVersionUID = 1L;
    Failed(String msg) { super(msg); }
}

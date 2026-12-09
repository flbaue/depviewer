package ex.app;

import ex.impl.Service;
import ex.util.Helper;

public class Main {
    public String start() {
        return Helper.help() + new Service().run();
    }
}

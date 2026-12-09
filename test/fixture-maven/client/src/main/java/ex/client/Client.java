package ex.client;

import ex.impl.Service;
import ex.util.Helper;

/** client has no copy of Helper and two modules it could come from: the reference is ambiguous. */
public class Client {
    public String go() {
        return Helper.help() + Helper.size() + new Service().run();   // size(): only app's copy has it
    }
}

package depviewer;

import java.io.DataInputStream;
import java.io.IOException;
import java.io.InputStream;
import java.util.ArrayList;
import java.util.List;
import java.util.Map;
import java.util.TreeMap;

/**
 * A reader of the parts of a class file that hold dependencies (spec FR-070): the class's name, its
 * source file, and for each method its lines and the methods, constructors and fields its code uses.
 * Java 17 has no class-file API, so this reads the format of the JVM specification, chapter 4, itself.
 */
final class ClassFiles {

    static final int CALL = 0, NEW = 1, FIELD = 2;
    static final int ACC_BRIDGE = 0x40, ACC_SYNTHETIC = 0x1000, ACC_ABSTRACT = 0x400;

    /** One use in a method's code: a call, a constructor call or a field access, at a line (0 if unknown). */
    static final class Ref {
        final int kind, line;
        final String owner, name, desc;

        Ref(int kind, String owner, String name, String desc, int line) {
            this.kind = kind; this.owner = owner; this.name = name; this.desc = desc; this.line = line;
        }
    }

    static final class Method {
        final int access;
        final String name, desc;
        int firstLine;   // the smallest line of its code, 0 without code or lines
        final List<Ref> refs = new ArrayList<>();

        Method(int access, String name, String desc) { this.access = access; this.name = name; this.desc = desc; }
    }

    static final class ClassInfo {
        String name, superName, sourceFile;   // internal names (a/b/C$D)
        final List<Method> methods = new ArrayList<>();
    }

    /** The parsed class, or null if the bytes are not a class file. */
    static ClassInfo read(InputStream in) throws IOException {
        DataInputStream d = new DataInputStream(in);
        if (d.readInt() != 0xCAFEBABE) return null;
        d.readUnsignedShort();   // minor
        d.readUnsignedShort();   // major
        Pool pool = new Pool(d);
        ClassInfo c = new ClassInfo();
        d.readUnsignedShort();   // access
        c.name = pool.className(d.readUnsignedShort());
        int sup = d.readUnsignedShort();
        c.superName = sup == 0 ? null : pool.className(sup);
        skip(d, 2 * d.readUnsignedShort());   // interfaces
        for (int i = d.readUnsignedShort(); i > 0; i--) {   // fields
            skip(d, 6);
            skipAttributes(d);
        }
        List<int[]> indy = new ArrayList<>();   // {method index, ref index}: invokedynamic, resolved after BootstrapMethods
        for (int i = d.readUnsignedShort(); i > 0; i--) {
            Method m = new Method(d.readUnsignedShort(), pool.utf8(d.readUnsignedShort()), pool.utf8(d.readUnsignedShort()));
            for (int a = d.readUnsignedShort(); a > 0; a--) {
                String an = pool.utf8(d.readUnsignedShort());
                int len = d.readInt();
                if (an.equals("Code")) code(d, pool, m, c.methods.size(), indy);
                else skip(d, len);
            }
            c.methods.add(m);
        }
        List<List<Integer>> bootstraps = new ArrayList<>();
        for (int a = d.readUnsignedShort(); a > 0; a--) {
            String an = pool.utf8(d.readUnsignedShort());
            int len = d.readInt();
            if (an.equals("SourceFile")) c.sourceFile = pool.utf8(d.readUnsignedShort());
            else if (an.equals("BootstrapMethods")) {
                for (int b = d.readUnsignedShort(); b > 0; b--) {
                    d.readUnsignedShort();   // the bootstrap method
                    List<Integer> args = new ArrayList<>();
                    for (int n = d.readUnsignedShort(); n > 0; n--) args.add(d.readUnsignedShort());
                    bootstraps.add(args);
                }
            } else skip(d, len);
        }
        // A lambda or method reference: its implementation method, which the bootstrap arguments hold.
        for (int[] x : indy) {
            Method m = c.methods.get(x[0]);
            Ref r = m.refs.get(x[1]);
            int b = Integer.parseInt(r.name);
            m.refs.set(x[1], null);
            if (b >= bootstraps.size()) continue;
            for (int arg : bootstraps.get(b)) {
                String[] h = pool.handle(arg);
                if (h != null) m.refs.set(x[1], new Ref(h[3].equals("<init>") ? NEW : CALL, h[1], h[3], h[4], r.line));
            }
        }
        for (Method m : c.methods) m.refs.removeIf(r -> r == null);
        return c;
    }

    static void code(DataInputStream d, Pool pool, Method m, int index, List<int[]> indy) throws IOException {
        skip(d, 4);   // max_stack, max_locals
        byte[] code = new byte[d.readInt()];
        d.readFully(code);
        skip(d, 8 * d.readUnsignedShort());   // exception table
        TreeMap<Integer, Integer> lines = new TreeMap<>();
        for (int a = d.readUnsignedShort(); a > 0; a--) {
            String an = pool.utf8(d.readUnsignedShort());
            int len = d.readInt();
            if (!an.equals("LineNumberTable")) { skip(d, len); continue; }
            for (int n = d.readUnsignedShort(); n > 0; n--) {
                int pc = d.readUnsignedShort(), line = d.readUnsignedShort();
                lines.merge(pc, line, Math::min);
            }
        }
        for (int line : lines.values()) if (m.firstLine == 0 || line < m.firstLine) m.firstLine = line;
        int pc = 0;
        while (pc < code.length) {
            int op = code[pc] & 0xff;
            Map.Entry<Integer, Integer> at = lines.floorEntry(pc);
            int line = at == null ? 0 : at.getValue();
            if (op >= 0xb2 && op <= 0xb9) {   // `new C` needs no ref of its own: the call of C's constructor follows
                String[] r = pool.member(u2(code, pc + 1));
                m.refs.add(new Ref(op <= 0xb5 ? FIELD : r[1].equals("<init>") ? NEW : CALL, r[0], r[1], r[2], line));
            } else if (op == 0xba) {
                m.refs.add(new Ref(CALL, null, String.valueOf(pool.bootstrapIndex(u2(code, pc + 1))), null, line));
                indy.add(new int[]{index, m.refs.size() - 1});
            }
            pc += length(code, pc);
        }
    }

    /** The length of the instruction at pc, with its operands. */
    static int length(byte[] code, int pc) {
        int op = code[pc] & 0xff;
        switch (op) {
            case 0xaa: {   // tableswitch
                int p = (pc + 4) & ~3;
                int low = s4(code, p + 4), high = s4(code, p + 8);
                return p + 12 + 4 * (high - low + 1) - pc;
            }
            case 0xab: {   // lookupswitch
                int p = (pc + 4) & ~3;
                return p + 8 + 8 * s4(code, p + 4) - pc;
            }
            case 0xc4:   // wide
                return (code[pc + 1] & 0xff) == 0x84 ? 6 : 4;
            default:
                return OPERANDS.charAt(op) - '0' + 1;
        }
    }

    /** Operand bytes of each opcode 0x00..0xff apart from the switches and wide (JVMS 6.5). */
    static final String OPERANDS =
            "0000000000000000" + "1212211111000000" + "0000000000000000" + "0000001111100000"   // 0x00-0x3f
            + "0000000000000000" + "0000000000000000" + "0000000000000000" + "0000000000000000" // 0x40-0x7f
            + "0000200000000000" + "0000000002222222" + "2222222221000000" + "0022222224421200" // 0x80-0xbf
            + "2200032244000000" + "0000000000000000" + "0000000000000000" + "0000000000000000"; // 0xc0-0xff

    static int u2(byte[] b, int i) { return (b[i] & 0xff) << 8 | (b[i + 1] & 0xff); }

    static int s4(byte[] b, int i) { return (b[i] & 0xff) << 24 | (b[i + 1] & 0xff) << 16 | (b[i + 2] & 0xff) << 8 | (b[i + 3] & 0xff); }

    static void skip(DataInputStream d, int n) throws IOException { d.skipNBytes(n); }

    static void skipAttributes(DataInputStream d) throws IOException {
        for (int a = d.readUnsignedShort(); a > 0; a--) {
            d.readUnsignedShort();
            skip(d, d.readInt());
        }
    }

    /** The constant pool, as far as dependencies need it. */
    static final class Pool {
        final int[] tag;
        final Object[] value;   // Utf8: String; Class, String, MethodType: index; refs, NameAndType, Dynamic: int[]

        Pool(DataInputStream d) throws IOException {
            int n = d.readUnsignedShort();
            tag = new int[n];
            value = new Object[n];
            for (int i = 1; i < n; i++) {
                int t = d.readUnsignedByte();
                tag[i] = t;
                switch (t) {
                    case 1: value[i] = d.readUTF(); break;
                    case 3: case 4: d.readInt(); break;
                    case 5: case 6: d.readLong(); i++; break;
                    case 7: case 8: case 16: case 19: case 20: value[i] = d.readUnsignedShort(); break;
                    case 9: case 10: case 11: case 12: case 17: case 18:
                        value[i] = new int[]{d.readUnsignedShort(), d.readUnsignedShort()}; break;
                    case 15: value[i] = new int[]{d.readUnsignedByte(), d.readUnsignedShort()}; break;
                    default: throw new IOException("constant pool tag " + t);
                }
            }
        }

        String utf8(int i) { return (String) value[i]; }

        String className(int i) { return utf8((Integer) value[i]); }

        /** A field or method reference: owner, name and descriptor. */
        String[] member(int i) {
            int[] r = (int[]) value[i];
            int[] nt = (int[]) value[r[1]];
            return new String[]{className(r[0]), utf8(nt[0]), utf8(nt[1])};
        }

        int bootstrapIndex(int i) { return ((int[]) value[i])[0]; }

        /** A method handle to a method: {kind, owner, name and type joined, name, descriptor}, else null. */
        String[] handle(int i) {
            if (i <= 0 || i >= tag.length || tag[i] != 15) return null;
            int[] h = (int[]) value[i];
            if (h[0] < 5) return null;   // a field handle
            String[] m = member(h[1]);
            return new String[]{String.valueOf(h[0]), m[0], m[1] + m[2], m[1], m[2]};
        }
    }
}
